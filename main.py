import os
import re
import datetime
import pandas as pd
import pdfplumber
import xlsxwriter
from fpdf import FPDF
from flask import Flask, render_template, request, send_from_directory, jsonify
from werkzeug.utils import secure_filename
import unicodedata
from dotenv import load_dotenv
from supabase import create_client, Client

load_dotenv() # Carrega as variáveis de ambiente do `.env`

app = Flask(__name__)

# --- CONFIGURAÇÕES ---
import time

BASE_DIR = os.path.abspath(os.path.dirname(__file__))
SUPABASE_URL = os.environ.get("SUPABASE_URL")
SUPABASE_KEY = os.environ.get("SUPABASE_KEY")
SUPABASE_BUCKET = os.environ.get("SUPABASE_BUCKET", "relatorios")

# Inicializa o cliente do Supabase apenas se as chaves existirem
supabase: Client = None
if SUPABASE_URL and SUPABASE_KEY:
    supabase = create_client(SUPABASE_URL, SUPABASE_KEY)
else:
    print("AVISO: Credenciais do Supabase não encontradas. O sistema não conseguirá salvar arquivos no Bucket.")
UPLOAD_FOLDER = os.path.join(BASE_DIR, 'uploads')
OUTPUT_FOLDER = os.path.join(BASE_DIR, 'outputs')

os.makedirs(UPLOAD_FOLDER, exist_ok=True)
os.makedirs(OUTPUT_FOLDER, exist_ok=True)

# ==============================================================================
# 0. FUNÇÕES UTILITÁRIAS
# ==============================================================================
def clear_output_folder():
    """Limpa a pasta de outputs deletando arquivos com mais de 1 hora."""
    now = time.time()
    for filename in os.listdir(OUTPUT_FOLDER):
        file_path = os.path.join(OUTPUT_FOLDER, filename)
        try:
            if os.path.isfile(file_path):
                # Deleta arquivos que foram modificados há mais de 3600 segundos (1 hora)
                if os.stat(file_path).st_mtime < now - 3600:
                    os.unlink(file_path)
        except Exception as e:
            pass

def upload_to_supabase(local_filepath, remote_filename):
    """Sobe um arquivo gerado para o bucket do Supabase."""
    if not supabase: 
        print("Supabase client não configurado.")
        return False
    try:
        with open(local_filepath, "rb") as f:
            supabase.storage.from_(SUPABASE_BUCKET).upload(
                file=f,
                path=remote_filename,
                file_options={"cache-control": "3600", "upsert": "true"}
            )
        return True
    except Exception as e:
        print(f"Erro ao subir arquivo para Supabase: {e}")
        return False

def clean_currency_general(value_str):
    if not value_str: return 0.0
    if isinstance(value_str, (int, float)): return float(value_str)
    clean = str(value_str).strip().replace('R$', '').strip()
    if ':' in clean: return 0.0
    try:
        if ',' in clean: clean = clean.replace('.', '').replace(',', '.')
        return float(clean)
    except: return 0.0

def normalize_header(header):
    """Padroniza cabeçalhos (remove acentos, espaços e caixa alta)."""
    if not isinstance(header, str): return str(header).upper()
    normalized = unicodedata.normalize('NFKD', header).encode('ASCII', 'ignore').decode('utf-8')
    return re.sub(r'[^A-Z0-9]', '', normalized.upper())

# ==============================================================================
# 1. MOTOR DE EXPORTAÇÃO (CORRIGIDO E INTELIGENTE)
# ==============================================================================
def format_field_strict(value, data_type, size):
    """
    Formata valores para TXT posicional.
    - Numérico: Zeros à esquerda (ex: 001).
    - Alfanumérico: Espaços à direita (ex: ABC  ).
    """
    # 1. Tratamento básico do valor
    if pd.isna(value) or value is None:
        str_val = ""
    else:
        str_val = str(value).strip()
        # Remove .0 de inteiros (ex: grau 5.0 -> 5)
        if str_val.endswith('.0'): str_val = str_val[:-2]

    # Corta se for maior que o tamanho
    str_val = str_val[:size]
    
    # 2. Aplicação da regra de tipo
    dtype_clean = data_type.upper().strip()
    
    if dtype_clean == "NUMÉRICO" or dtype_clean == "NUMERICO":
        # Se vazio, vira zeros
        if str_val == "": return "0" * size
        # Remove caracteres não numéricos para segurança
        nums_only = re.sub(r'[^0-9]', '', str_val)
        return nums_only.zfill(size)
    else:
        # Se vazio, vira espaços
        return str_val.ljust(size)

def find_header_row(filepath):
    """Procura em qual linha está o cabeçalho."""
    # Lê as primeiras 20 linhas sem cabeçalho
    try: df_temp = pd.read_excel(filepath, header=None, nrows=20)
    except: 
        try: df_temp = pd.read_csv(filepath, header=None, nrows=20, encoding='latin-1', sep=None, engine='python')
        except: return 0 # Falhou, assume 0

    # Procura linha que tenha palavras chave
    for i, row in df_temp.iterrows():
        row_str = " ".join([str(x).upper() for x in row.values])
        # Se tiver "CONTA" e "DESCRIÇÃO" ou "NIVEL" na mesma linha, é o cabeçalho
        if ("CONTA" in row_str and "DESCRI" in row_str) or ("CONTA" in row_str and "NIVEL" in row_str):
            return i
    return 0

def generate_contabil_txt(filepath):
    try:
        # 1. Detectar cabeçalho
        header_row = find_header_row(filepath)
        
        # 2. Ler Arquivo Completo
        try: df = pd.read_excel(filepath, header=header_row)
        except:
            try: df = pd.read_csv(filepath, header=header_row, encoding='utf-8', sep=None, engine='python')
            except:
                try: df = pd.read_csv(filepath, header=header_row, encoding='latin-1', sep=None, engine='python')
                except Exception as e: return None, f"Erro leitura: {e}"

        # 3. Mapa de Sinônimos (Para encontrar suas colunas independente do nome)
        # Chave = Nome no Layout (simplificado) | Valor = Lista de possíveis nomes no Excel
        synonyms = {
            'CODIGO': ['CONTAANALITICA', 'CODIGODACONTA', 'CONTA', 'CODIGO'],
            'REDUZIDO': ['CODIGOREDUZIDO', 'REDUZIDO', 'RED'],
            'DESCRICAO': ['DESCRICAOCONTA', 'DESCRICAO', 'NOME', 'HISTORICO', 'NOMEDACONTA'],
            'GRAU': ['NIVEL', 'GRAU', 'CLASSIFICACAO'],
            'REFERENCIAL': ['PLANOREFERENCIAL', 'REFERENCIAL', 'REF'],
            'ANS': ['PLANOANS', 'ANS'],
            'CNPJ': ['CNPJ', 'CPF', 'CNPJCPFCLIENTEFORNECEDOR']
        }

        # Normaliza colunas do arquivo para facilitar busca
        file_cols_norm = {normalize_header(c): c for c in df.columns}

        # 4. Definição do Layout (Baseado no seu PDF)
        layout_rules = [
            {'key': 'ESPACO_FIXO_1', 'tam': 5, 'tipo': 'ALFANUMÉRICO', 'map': None}, # Fixo
            {'key': 'CODIGO', 'tam': 36, 'tipo': 'ALFANUMÉRICO', 'map': 'CODIGO'},
            {'key': 'REDUZIDO', 'tam': 10, 'tipo': 'ALFANUMÉRICO', 'map': 'REDUZIDO'},
            {'key': 'DESCRICAO', 'tam': 40, 'tipo': 'ALFANUMÉRICO', 'map': 'DESCRICAO'},
            {'key': 'GRAU', 'tam': 2, 'tipo': 'NUMÉRICO', 'map': 'GRAU'},
            {'key': 'ESPACO_FIXO_2', 'tam': 2, 'tipo': 'ALFANUMÉRICO', 'map': None}, # Fixo
            {'key': 'REFERENCIAL', 'tam': 40, 'tipo': 'ALFANUMÉRICO', 'map': 'REFERENCIAL'},
            {'key': 'ANS', 'tam': 18, 'tipo': 'ALFANUMÉRICO', 'map': 'ANS'},
            {'key': 'CNPJ', 'tam': 18, 'tipo': 'ALFANUMÉRICO', 'map': 'CNPJ'}
        ]

        lines = []

        # 5. Processamento
        for index, row in df.iterrows():
            # Ignora linhas totalmente vazias ou cabeçalhos repetidos
            if pd.isna(row).all(): continue
            
            line_content = ""
            
            for field in layout_rules:
                target_map = field['map']
                
                val = ""
                # Se tem mapeamento, tenta buscar o valor
                if target_map:
                    possible_names = synonyms.get(target_map, [])
                    found_col = None
                    
                    # Procura qual coluna do Excel bate com os sinônimos
                    for name in possible_names:
                        if name in file_cols_norm:
                            found_col = file_cols_norm[name]
                            break
                    
                    if found_col:
                        val = row[found_col]
                
                # Se não tem mapa (é campo fixo ESPAÇO), val continua vazio ""
                
                # Formata (Aqui "" vira espaços ou zeros dependendo do tipo)
                line_content += format_field_strict(val, field['tipo'], field['tam'])
            
            lines.append(line_content)

        full_content = "\r\n".join(lines)
        
        output_filename = f"PLANO_EXPORTADO_{datetime.datetime.now().strftime('%H%M%S')}.txt"
        output_path = os.path.join(OUTPUT_FOLDER, output_filename)
        
        with open(output_path, 'w', encoding='cp1252', errors='replace') as f:
            f.write(full_content)
            
        return output_filename, None

    except Exception as e:
        print(f"Erro exportador: {str(e)}")
        return None, f"Falha ao gerar o Layout Contábil: {str(e)}"

# ==============================================================================
# 2. MOTOR: PGDAS
# ==============================================================================
def extract_rows_from_pdf_pgdas(pdf_path):
    rows_output = []
    empresa_info = {"Nome Empresarial": "Não encontrado", "CNPJ": "Não encontrado", "Período": "Não encontrado", "Arquivo": os.path.basename(pdf_path)}
    try:
        with pdfplumber.open(pdf_path) as pdf:
            full_text = ""
            for page in pdf.pages: full_text += page.extract_text() + "\n"
            text_linear = re.sub(r'\n+', '\n', full_text)
            
            if m := re.search(r'\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}', full_text): empresa_info["CNPJ"] = m.group(0)
            if m := re.search(r'Nome empresarial:\s*\n?(.*)', full_text, re.IGNORECASE): empresa_info["Nome Empresarial"] = m.group(1).strip()
            if m := re.search(r'Período de Apuração:\s*(\d{2}/\d{2}/\d{4})', full_text): empresa_info["Período"] = m.group(1).strip()
            
            receita_total = 0.0
            debito_total = 0.0
            
            if m := re.search(r'Receita Bruta Auferida.*?([\d\.]+,\d{2})', text_linear, re.DOTALL | re.IGNORECASE):
                receita_total = clean_currency_general(m.group(1))
            elif m2 := re.search(r'Receita Bruta do PA \(RPA\) Competência.*?([\d\.]+,\d{2})', text_linear, re.DOTALL):
                receita_total = clean_currency_general(m2.group(1))
                
            if m := re.search(r'2\.8\)\s*Total Geral da Empresa(.*)', text_linear, re.DOTALL):
                vals = re.findall(r'([\d\.]+,\d{2})', m.group(1))
                if vals: debito_total = clean_currency_general(vals[-1])
            elif m2 := re.search(r'Valor Total do Débito Declarado.*?([\d\.]+,\d{2})', text_linear, re.DOTALL):
                val = clean_currency_general(m2.group(1))
                if val != receita_total: debito_total = val
                
            rows_output.append({**empresa_info, "Nº": "Geral", "Tipo": "Receita Total", "Descrição": "Receita Bruta Acumulada", "Valor": receita_total})
            rows_output.append({**empresa_info, "Nº": "Geral", "Tipo": "Imposto Total", "Descrição": "Débito Total Declarado", "Valor": debito_total})
            
            pattern = r'Valor do Débito por Tributo para a Atividade \(R\$\):\s*(.*?)Receita Bruta Informada.*?\s(R\$\s*[\d\.]+,\d{2})(.*?)(?=Parcela|Valor do Débito|Totais do Estabelecimento)'
            for idx, match in enumerate(re.finditer(pattern, text_linear, re.DOTALL | re.IGNORECASE)):
                desc = re.sub(r'\s+', ' ', match.group(1)).strip()
                rec = clean_currency_general(match.group(2).replace('R$', '').strip())
                vals_imp = re.findall(r'([\d\.]+,\d{2})', match.group(3))
                imp = clean_currency_general(vals_imp[-1]) if vals_imp else 0.0
                rows_output.append({**empresa_info, "Nº": str(idx + 1), "Tipo": "Receita Ativ.", "Descrição": desc, "Valor": rec})
                rows_output.append({**empresa_info, "Nº": str(idx + 1), "Tipo": "Imposto Ativ.", "Descrição": desc, "Valor": imp})
    except Exception as e:
        print(f"Erro PGDAS extração: {str(e)}")
        pass
    return rows_output

# ==============================================================================
# 3. MOTOR: PLANO DE CONTAS (PDF to Excel)
# ==============================================================================
def extract_plano_contas_pdf(pdf_path):
    rows_output = []
    try:
        with pdfplumber.open(pdf_path) as pdf:
            for page in pdf.pages: 
                text = page.extract_text()
                if not text: continue
                lines = text.split('\n')
                for line in lines:
                    line = line.strip()
                    if any(x in line.upper() for x in ['DATA:', 'FOLHA:', 'PÁGINA:', 'EMPRESA:', 'CNPJ:']): continue
                    match = re.search(r'^(\d+(?:\.\d+)*)\s+(?:-|–)?\s*(.*)', line)
                    if match:
                        conta = match.group(1).strip()
                        descricao = match.group(2).strip()
                        if len(conta) < 1 or len(descricao) < 2: continue
                        if "/" in conta: continue
                        nivel = conta.count('.') + 1
                        rows_output.append({"NIVEL": nivel, "CONTA ANALITICA": conta, "DESCRIÇÃO CONTA": descricao})
    except Exception as e: pass
    return rows_output

# ==============================================================================
# 4. MOTOR: BALANCETE
# ==============================================================================
def parse_account_line(text_line):
    cod_reduzido = ""
    cod_analitico = ""
    match_red = re.search(r'\((\d+)\)', text_line)
    if match_red:
        cod_reduzido = match_red.group(1)
        text_line = text_line.replace(match_red.group(0), " ").strip()
    text_line = re.sub(r'^[-–]\s*', '', text_line).strip() 
    match_ana = re.match(r'^([\d\.]+)', text_line)
    if match_ana:
        possible_ana = match_ana.group(1)
        if '.' in possible_ana or len(possible_ana) > 0:
            cod_analitico = possible_ana.strip('.')
            text_line = text_line[len(possible_ana):].strip()
    descricao = re.sub(r'^[-–.]\s*', '', text_line).strip()
    return cod_analitico, cod_reduzido, descricao

def find_company_name_robust(lines):
    cnpj_val = ""
    company_name = "NOME NAO ENCONTRADO"
    clean_lines = [line.strip() for line in lines if line.strip()]
    for i, line in enumerate(clean_lines):
        if "CNPJ" in line.upper():
            m = re.search(r'\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}', line)
            if m: cnpj_val = m.group(0)
            if i > 0:
                prev_line = clean_lines[i-1]
                if len(prev_line) > 3 and not any(x in prev_line for x in ["Página", "Hora", "Emissão"]):
                    company_name = prev_line
    if company_name != "NOME NAO ENCONTRADO":
        separadores = ['DATA:', 'FOLHA:', 'PÁGINA:', 'HORA:', 'CNPJ:']
        upper_name = company_name.upper()
        for sep in separadores:
            if sep in upper_name:
                index = upper_name.find(sep)
                company_name = company_name[:index]
        company_name = company_name.strip()
    return company_name, cnpj_val

def extract_balancete_pdf(pdf_path):
    rows_output = []
    current_info = {"COD_EMPRESA": "", "CNPJ": "", "PERIODO_RAW": "", "TIPO_RELATORIO": "Padrao"}
    try:
        with pdfplumber.open(pdf_path) as pdf:
            if len(pdf.pages) > 0:
                first_page_text = pdf.pages[0].extract_text()
                if first_page_text:
                    lines_head = first_page_text.split('\n')
                    empresa, cnpj = find_company_name_robust(lines_head)
                    current_info["COD_EMPRESA"] = empresa
                    current_info["CNPJ"] = cnpj
                    for line in lines_head[:30]:
                        if any(k in line.upper() for k in ["PERIODO:", "MÊS/ANO:", "COMPETÊNCIA:"]):
                            m = re.search(r'[:\s]((?:\d{2}/\d{4})|(?:[A-Za-z]+\s+a\s+[A-Za-z]+/\d{4}))', line, re.IGNORECASE)
                            if m: current_info["PERIODO_RAW"] = m.group(1)

            for page in pdf.pages:
                text = page.extract_text()
                if not text: continue
                lines = text.split('\n')
                for line in lines:
                    line = line.strip()
                    if not line: continue
                    regex_vals = r'(\d{1,3}(?:[.,]\d{3})*[.,]\d{2}\s*[DC]?)'
                    matches = list(re.finditer(regex_vals, line))
                    if not matches: continue
                    
                    first_val_idx = matches[0].start()
                    desc_text = line[:first_val_idx].strip()
                    if len(desc_text) < 3: continue
                    
                    cod_ana, cod_red, desc_final = parse_account_line(desc_text)
                    if not cod_ana and len(desc_text) < 5: continue
                    
                    vals_found = matches[-4:] if len(matches) >= 4 else matches[-3:]
                    
                    def get_val_dc(m_obj):
                        s = m_obj.group(0).upper().strip()
                        ind = 'D' if s.endswith('D') else ('C' if s.endswith('C') else '')
                        val = clean_currency_general(s.replace('D','').replace('C',''))
                        return val, ind

                    v_ant, dc_ant, v_deb, v_cred, v_fin, dc_fin = 0.0, "", 0.0, 0.0, 0.0, ""
                    
                    if len(vals_found) == 4:
                        v_ant, dc_ant = get_val_dc(vals_found[0])
                        v_deb, _ = get_val_dc(vals_found[1])
                        v_cred, _ = get_val_dc(vals_found[2])
                        v_fin, dc_fin = get_val_dc(vals_found[3])
                    elif len(vals_found) == 3:
                        v_deb, _ = get_val_dc(vals_found[0])
                        v_cred, _ = get_val_dc(vals_found[1])
                        v_fin, dc_fin = get_val_dc(vals_found[2])
                        
                    rows_output.append({
                        "COD_EMPRESA": current_info["COD_EMPRESA"], "CNPJ": current_info["CNPJ"], 
                        "PERIODO": current_info["PERIODO_RAW"], "CONTA_ANALITICA": cod_ana, 
                        "CONTA_REDUZIDA": cod_red, "DESCRIÇÃO": desc_final, 
                        "SALDO_ANTERIOR": v_ant, "D/C_ANT": dc_ant, "DEBITO": v_deb, 
                        "CREDITO": v_cred, "SALDO_FINAL": v_fin, "D/C_FINAL": dc_fin
                    })
    except: pass
    return rows_output

# ==============================================================================
# 5. MOTOR: FOLHA DE PAGAMENTO
# ==============================================================================
def extract_folha_pdf(pdf_path):
    rows = []
    filename = os.path.basename(pdf_path)
    try:
        with pdfplumber.open(pdf_path) as pdf:
            full_text = ""
            for p in pdf.pages: full_text += p.extract_text() + "\n"
            lines_global = full_text.split('\n')
            
            empresa_global = "EMPRESA NÃO IDENTIFICADA"
            cnpj_global = "NÃO INFORMADO"
            setor_global = "GERAL"
            periodo_global = ""
            
            # Buscar CNPJ globalmente nas primeiras páginas
            m_cnpj = re.search(r'\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}', full_text)
            if m_cnpj: cnpj_global = m_cnpj.group(0)

            # Buscar Setor globalmente com a nova chave Dominio
            m_setor = re.search(r'(?:SETOR|DEPTO)(?:[.:])\s*([^-\n]+)(?:-\s*SETOR[^-\n]+)?(?:-\s*SEÇÃO[^-\n]+)?-\s*([^\n]+)', full_text, re.IGNORECASE)
            if m_setor: 
                setor_global = m_setor.group(2).strip()
            else:
                m_setor2 = re.search(r'(?:SETOR|DEPTO|LOCAL|DEPARTAMENTO):\s*([^\n]+)', full_text, re.IGNORECASE)
                if m_setor2: setor_global = m_setor2.group(1).strip()

            for line in lines_global[:15]:
                upper = line.upper()
                if "EMPRESA:" in upper:
                    empresa_global = line.split(":", 1)[1].strip()
                elif "CNPJ:" in upper and len(line) > 20:
                     parts = line.split("CNPJ:")
                     if len(parts) > 0 and len(parts[0].strip()) > 3:
                         empresa_global = parts[0].strip()
                if "COMPETÊNCIA:" in upper or "MÊS:" in upper:
                    periodo_global = line.split(":", 1)[1].strip()

            if "EMPRESA NÃO" in empresa_global:
                for line in lines_global[:10]:
                    if re.match(r'^\d+\s*-\s*[A-Z]', line):
                        empresa_global = line.strip()
                        break
                    
                # Tentativa Dominio: \d{4}-NOME DA EMPRESA LTDA
                m_empresa = re.search(r'^\d{4}-(.+?(?:LTDA|S/A|ME|EPP|SS|S\.A\.))', full_text, re.MULTILINE|re.IGNORECASE)
                if m_empresa:
                    empresa_global = m_empresa.group(1).strip()
            
            # Limpa o CNPJ de dentro do nome da empresa para evitar duplicidade na leitura
            if cnpj_global in empresa_global:
                empresa_global = empresa_global.replace(cnpj_global, "").replace("CNPJ:", "").strip()

            current_tipo = "PROVENTO"
            for page in pdf.pages:
                text = page.extract_text(layout=True) if page.extract_text(layout=True) else page.extract_text()
                if not text: continue
                lines = text.split('\n')
                for line in lines:
                    if not line.strip(): continue
                    
                    upper = line.strip().upper()
                    if "TOTAIS DA FOLHA" in upper or "TRANSPORTADOR AUTÔNOMO" in upper or "SALÁRIO EDUCAÇÃO" in upper:
                        continue
                    if upper.startswith("PROVENTOS"): current_tipo = "PROVENTO"; continue
                    if upper.startswith("DESCONTOS"): current_tipo = "DESCONTO"; continue
                    if upper.startswith("INFORMATIVA") or upper.startswith("BASES"): current_tipo = "INFORMATIVA"; continue
                    if "RUBRICA" in upper or "TOTAL:" in upper or "PÁGINA:" in upper: continue

                    # Regex poderoso para fatiar rubricas múltiplas de uma mesma linha
                    # Encontra Código + Descrição + [Referencia Opcional] + Valor
                    pattern = r'(\d{1,4})\s+([A-Za-zÀ-ÿ0-9\s\.\-\/()%]+?)\s+([\d.,]+)(?:\s+([\d.,]+))?(?=\s+\d{1,4}\s+[A-Za-zÀ-ÿ0-9]|\s*$)'
                    matches = list(re.finditer(pattern, line))
                    
                    for m in matches:
                        codigo = m.group(1)
                        descricao = m.group(2).strip()
                        g3 = m.group(3)
                        g4 = m.group(4)
                        
                        if g4:
                            referencia = g3
                            valor_str = g4
                        else:
                            referencia = ""
                            valor_str = g3

                        # Limpeza de falsos positivos
                        if len(descricao) < 2 or ":" in valor_str or "/" in valor_str:
                            continue
                            
                        # Determina se a rubrica é Provento ou Desconto via posição X
                        # Reduzimos para > 35 para garantir que qualquer rubrica na coluna da direita seja Desconto
                        if m.start() > 35:
                            tipo_real = "DESCONTO"
                        else:
                            tipo_real = "PROVENTO"
                            
                        # Tratamento para bases e valores finais (Informativos)
                        upper_desc = descricao.upper()
                        if "BASE" in upper_desc or "LÍQUIDO" in upper_desc:
                            tipo_real = "INFORMATIVA"
                        elif "F.G.T.S." in upper_desc or "FGTS" in upper_desc:
                            # Algumas contabilidades consideram o FGTS como desconto ou provento, mas geralmente é uma base/informativo
                            tipo_real = "DESCONTO" if m.start() > 35 else "INFORMATIVA"

                        rows.append({
                            "ARQUIVO": filename, "CNPJ": cnpj_global, "NOME_EMPRESA": empresa_global, 
                            "SETOR": setor_global, "PERIODO": periodo_global,
                            "TIPO_SUGERIDO": tipo_real, "CODIGO": codigo, "EVENTO": descricao,
                            "REFERENCIA": referencia, "VALOR": clean_currency_general(valor_str)
                        })
    except Exception as e:
        print(f"Erro processando PDF {filename}: {e}")
        raise ValueError(f"O arquivo {filename} não parece ser um resumo de folha válido ou está protegido.")
    return rows

def extract_folha_csv(csv_path):
    rows = []
    filename = os.path.basename(csv_path)
    try:
        try: df = pd.read_csv(csv_path, sep=None, engine='python', encoding='latin-1')
        except: df = pd.read_excel(csv_path)

        df.columns = [str(c).upper().strip() for c in df.columns]
        col_evento = next((c for c in df.columns if "EVENTO" in c or "RUBRICA" in c), None)
        col_desc = next((c for c in df.columns if "DESCRI" in c or "NOME" in c), None)
        col_val = next((c for c in df.columns if "VALOR CALC" in c or "VALOR" == c), None)
        col_empresa = next((c for c in df.columns if "EMPRESA" in c), None)
        col_comp = next((c for c in df.columns if "COMPETENCIA" in c or "PERIODO" in c), None)
        col_cod = next((c for c in df.columns if "CODIGO" in c), None)
        col_ref = next((c for c in df.columns if "REF" in c), None)
        
        if col_val:
            for _, row in df.iterrows():
                codigo = str(row[col_cod]) if col_cod else str(row[col_evento]) if col_evento else ""
                descricao = str(row[col_desc]) if col_desc else str(row[col_evento]) if col_evento else ""
                rows.append({
                    "ARQUIVO": filename, "CNPJ": "Importado", 
                    "NOME_EMPRESA": str(row[col_empresa]) if col_empresa else "Importado",
                    "SETOR": "Importado", "PERIODO": str(row[col_comp]) if col_comp else "", 
                    "TIPO_SUGERIDO": "IMPORTADO", "CODIGO": codigo, "EVENTO": descricao, 
                    "REFERENCIA": str(row[col_ref]) if col_ref else "",
                    "VALOR": clean_currency_general(row[col_val])
                })
    except Exception as e: print(f"Erro CSV Folha: {e}")
    return rows

# ==============================================================================
# 6. GERADOR DE RELATÓRIO PDF (Plano)
# ==============================================================================
class PDFPlano(FPDF):
    def header(self):
        self.set_font('Arial', 'B', 12)
        self.cell(0, 10, 'RELATÓRIO DE PLANO DE CONTAS', 0, 1, 'C')
        self.ln(5)
        self.set_font('Arial', 'B', 9)
        self.set_fill_color(240, 240, 240)
        self.cell(15, 8, 'Nível', 1, 0, 'C', 1)
        self.cell(40, 8, 'Conta Analítica', 1, 0, 'L', 1)
        self.cell(20, 8, 'Reduz.', 1, 0, 'C', 1)
        self.cell(0, 8, 'Descrição', 1, 1, 'L', 1)
    def footer(self):
        self.set_y(-15)
        self.set_font('Arial', 'I', 8)
        self.cell(0, 10, f'Página {self.page_no()}', 0, 0, 'C')

def generate_pdf_from_excel(filepath):
    try:
        try: df_raw = pd.read_csv(filepath, header=None, sep=None, engine='python', encoding='utf-8')
        except: 
            try: df_raw = pd.read_csv(filepath, header=None, sep=None, engine='python', encoding='latin-1')
            except: df_raw = pd.read_excel(filepath, header=None)

        if df_raw is None or df_raw.empty: return None, "Arquivo vazio."
        df_raw = df_raw.dropna(how='all').reset_index(drop=True)

        company_name = "RELATÓRIO IMPORTADO"
        for i in range(min(5, len(df_raw))):
            row_str = " ".join([str(x) for x in df_raw.iloc[i].tolist() if pd.notna(x)])
            if len(row_str) > 5 and not any(x in row_str.upper() for x in ["FOLHA", "PÁGINA", "DATA"]):
                company_name = row_str[:50]
                break

        col_conta_idx = -1
        col_desc_idx = -1
        col_nivel_idx = -1
        start_row = 0
        keywords_conta = ["CONTA", "CODIGO", "CÓDIGO", "CLASSIFICA"]
        keywords_desc = ["DESCRI", "NOME", "HISTORICO"]

        for i in range(min(30, len(df_raw))):
            row_vals = [str(x).upper().strip() for x in df_raw.iloc[i].tolist()]
            has_conta = any(k in val for val in row_vals for k in keywords_conta)
            has_desc = any(k in val for val in row_vals for k in keywords_desc)
            if has_conta and has_desc:
                start_row = i + 1
                for idx, val in enumerate(row_vals):
                    if any(k in val for k in keywords_conta) and col_conta_idx == -1: col_conta_idx = idx
                    elif any(k in val for k in keywords_desc) and col_desc_idx == -1: col_desc_idx = idx
                    elif any(k in val for k in ["NIVEL", "GRAU"]) and col_nivel_idx == -1: col_nivel_idx = idx
                break
        
        if col_conta_idx == -1 or col_desc_idx == -1:
             return None, "Colunas não identificadas."

        pdf = PDFPlano(orientation='P', unit='mm', format='A4')
        pdf.set_auto_page_break(auto=True, margin=15)
        pdf.add_page()
        pdf.set_font('Arial', '', 10)
        nome_empresa_safe = str(company_name).encode('latin-1', 'replace').decode('latin-1')
        pdf.cell(0, 5, f"Empresa: {nome_empresa_safe}", 0, 1, 'L')
        pdf.ln(5)
        pdf.set_font('Arial', '', 8)

        for i in range(start_row, len(df_raw)):
            try:
                conta = str(df_raw.iloc[i, col_conta_idx]).strip()
                descricao = str(df_raw.iloc[i, col_desc_idx]).strip()
            except: continue
            if len(conta) < 1 or "nan" in conta.lower(): continue
            if any(k in conta.upper() for k in keywords_conta): continue

            nivel = "1"
            if col_nivel_idx != -1:
                try: 
                    raw_nivel = df_raw.iloc[i, col_nivel_idx]
                    if pd.notna(raw_nivel): nivel = str(int(float(raw_nivel)))
                except: pass
            else:
                nivel = str(conta.count('.') + 1)
            
            indent = 0
            if nivel.isdigit(): indent = (int(nivel) - 1) * 2
            desc_fmt = (">" * int(indent)) + " " + descricao
            conta_safe = conta[:25].encode('latin-1', 'replace').decode('latin-1')
            desc_safe = desc_fmt[:65].encode('latin-1', 'replace').decode('latin-1')
            
            pdf.cell(15, 6, nivel[:5], 1, 0, 'C')
            pdf.cell(40, 6, conta_safe, 1, 0, 'L')
            pdf.cell(20, 6, "", 1, 0, 'C') 
            pdf.cell(0, 6, desc_safe, 1, 1, 'L')

        output_filename = f"Relatorio_Plano_{datetime.datetime.now().strftime('%H%M%S')}.pdf"
        output_path = os.path.join(OUTPUT_FOLDER, output_filename)
        pdf.output(output_path)
        return output_filename, None
    except Exception as e: return None, str(e)


# ==============================================================================
# ROTAS FLASK
# ==============================================================================

@app.route('/')
def home(): return render_template('home.html')

@app.route('/pgdas')
def pgdas_index(): return render_template('pgdas.html')

@app.route('/balancete')
def balancete_index(): return render_template('balancete.html')

@app.route('/plano-contas')
def plano_contas_index(): return render_template('plano_contas.html')

@app.route('/layout-contas')
def layout_contas_index(): return render_template('layout_contas.html')

@app.route('/folha')
def folha_index(): return render_template('folha.html')

@app.route('/exportador')
def exportador_index(): return render_template('exportador.html')

# -- UPLOADS --

@app.route('/upload-exportador', methods=['POST'])
def upload_exportador():
    clear_output_folder()
    if 'file' not in request.files:
        return jsonify({'error': 'Nenhum arquivo enviado.'}), 400
    
    file = request.files['file']
    if file.filename == '':
        return jsonify({'error': 'Arquivo não selecionado.'}), 400

    filename = secure_filename(file.filename)
    temp_path = os.path.join(UPLOAD_FOLDER, filename)
    file.save(temp_path)

    # Chama o motor específico
    out_name, error = generate_contabil_txt(temp_path)
    
    try: os.remove(temp_path)
    except: pass

    if error: return jsonify({'error': error}), 400

    # UP para Supabase
    if out_name:
        out_path = os.path.join(OUTPUT_FOLDER, out_name)
        upload_to_supabase(out_path, out_name)

    return jsonify({'success': True, 'filename': out_name})


@app.route('/upload', methods=['POST'])
def upload_pgdas():
    clear_output_folder()
    uploaded_files = request.files.getlist('files')
    final_dataset = []
    for file in uploaded_files:
        temp_path = os.path.join(UPLOAD_FOLDER, file.filename)
        file.save(temp_path)
        final_dataset.extend(extract_rows_from_pdf_pgdas(temp_path))
        os.remove(temp_path)
    
    if not final_dataset: return jsonify({'error': 'Erro PGDAS ou nenhum dado encontrado'}), 400
    
    output_filename = f"Relatorio_PGDAS_{datetime.datetime.now().strftime('%H%M%S')}.xlsx"
    df = pd.DataFrame(final_dataset)
    with pd.ExcelWriter(os.path.join(OUTPUT_FOLDER, output_filename), engine='xlsxwriter') as writer:
        df.to_excel(writer, index=False, sheet_name='Dados')
        workbook = writer.book
        worksheet = writer.sheets['Dados']
        
        # Formatação de Cabeçalho
        header_format = workbook.add_format({
            'bold': True, 'text_wrap': True, 'valign': 'top',
            'fg_color': '#0ea5e9', 'font_color': 'white', 'border': 1
        })
        for col_num, value in enumerate(df.columns.values):
            worksheet.write(0, col_num, value, header_format)
            
        # Formatação de Moeda
        money_format = workbook.add_format({'num_format': 'R$ #,##0.00'})
        worksheet.set_column('A:D', 25)
        worksheet.set_column('E:E', 20, money_format)
        worksheet.autofilter(0, 0, len(df), len(df.columns) - 1)
        
    out_path = os.path.join(OUTPUT_FOLDER, output_filename)
    upload_to_supabase(out_path, output_filename)
        
    return jsonify({'success': True, 'filename': output_filename})

@app.route('/upload-plano', methods=['POST'])
def upload_plano():
    clear_output_folder()
    uploaded_files = request.files.getlist('files')
    final_dataset = []
    for file in uploaded_files:
        temp_path = os.path.join(UPLOAD_FOLDER, file.filename)
        file.save(temp_path)
        final_dataset.extend(extract_plano_contas_pdf(temp_path))
        os.remove(temp_path)
        
    if not final_dataset: return jsonify({'error': 'Erro Plano de Contas: Nenhum dado extraído.'}), 400
    
    output_filename = f"Plano_Contas_{datetime.datetime.now().strftime('%H%M%S')}.xlsx"
    df = pd.DataFrame(final_dataset)
    cols = [c for c in ["NIVEL", "CONTA ANALITICA", "DESCRIÇÃO CONTA"] if c in df.columns]
    df = df[cols]
    
    with pd.ExcelWriter(os.path.join(OUTPUT_FOLDER, output_filename), engine='xlsxwriter') as writer:
        df.to_excel(writer, index=False, sheet_name='Dados')
        workbook = writer.book
        worksheet = writer.sheets['Dados']
        
        header_format = workbook.add_format({
            'bold': True, 'fg_color': '#22c55e', 'font_color': 'white', 'border': 1
        })
        for col_num, value in enumerate(df.columns.values):
            worksheet.write(0, col_num, value, header_format)
            
        worksheet.set_column('A:A', 10)
        worksheet.set_column('B:B', 25)
        worksheet.set_column('C:C', 60)
        worksheet.autofilter(0, 0, len(df), len(df.columns) - 1)
        
    out_path = os.path.join(OUTPUT_FOLDER, output_filename)
    upload_to_supabase(out_path, output_filename)

    return jsonify({'success': True, 'filename': output_filename})

@app.route('/upload-balancete', methods=['POST'])
def upload_balancete():
    clear_output_folder()
    uploaded_files = request.files.getlist('files')
    final_dataset = []
    for file in uploaded_files:
        temp_path = os.path.join(UPLOAD_FOLDER, file.filename)
        file.save(temp_path)
        final_dataset.extend(extract_balancete_pdf(temp_path))
        os.remove(temp_path)
        
    if not final_dataset: return jsonify({'error': 'Não foi possível extrair dados válidos.'}), 400
    
    output_filename = f"Balancete_Consolidado_{datetime.datetime.now().strftime('%H%M%S')}.xlsx"
    df = pd.DataFrame(final_dataset)
    with pd.ExcelWriter(os.path.join(OUTPUT_FOLDER, output_filename), engine='xlsxwriter') as writer:
        df.to_excel(writer, index=False, sheet_name='Dados')
        workbook = writer.book
        worksheet = writer.sheets['Dados']
        
        header_format = workbook.add_format({
            'bold': True, 'fg_color': '#a855f7', 'font_color': 'white', 'border': 1
        })
        for col_num, value in enumerate(df.columns.values):
            worksheet.write(0, col_num, value, header_format)
            
        money_format = workbook.add_format({'num_format': '#,##0.00'})
        worksheet.set_column('A:D', 20)
        worksheet.set_column('E:E', 15)
        worksheet.set_column('F:F', 40)
        worksheet.set_column('G:K', 15, money_format)
        worksheet.autofilter(0, 0, len(df), len(df.columns) - 1)
        
    out_path = os.path.join(OUTPUT_FOLDER, output_filename)
    upload_to_supabase(out_path, output_filename)

    return jsonify({'success': True, 'filename': output_filename})

@app.route('/upload-layout-contas', methods=['POST'])
def upload_layout_contas():
    clear_output_folder()
    if not request.files.getlist('files'): return jsonify({'error': 'Nenhum arquivo enviado'}), 400
    file = request.files.getlist('files')[0]
    temp_path = os.path.join(UPLOAD_FOLDER, secure_filename(file.filename))
    file.save(temp_path)
    filename, error = generate_pdf_from_excel(temp_path)
    os.remove(temp_path)
    if error: return jsonify({'error': error}), 400

    if filename:
        out_path = os.path.join(OUTPUT_FOLDER, filename)
        upload_to_supabase(out_path, filename)

    return jsonify({'success': True, 'filename': filename})

@app.route('/upload-folha', methods=['POST'])
def upload_folha():
    clear_output_folder()
    uploaded_files = request.files.getlist('files')
    final_dataset = []
    for file in uploaded_files:
        filename = secure_filename(file.filename)
        temp_path = os.path.join(UPLOAD_FOLDER, filename)
        file.save(temp_path)
        if filename.lower().endswith('.pdf'):
            data = extract_folha_pdf(temp_path)
            final_dataset.extend(data)
        elif filename.lower().endswith(('.csv', '.xlsx', '.xls')):
            data = extract_folha_csv(temp_path)
            final_dataset.extend(data)
        os.remove(temp_path)

    if not final_dataset: return jsonify({'error': 'Nenhum dado de Folha encontrado.'}), 400

    output_filename = f"Relatorio_Folha_{datetime.datetime.now().strftime('%H%M%S')}.xlsx"
    path = os.path.join(OUTPUT_FOLDER, output_filename)
    df = pd.DataFrame(final_dataset)
    cols_order = ["ARQUIVO", "CNPJ", "NOME_EMPRESA", "SETOR", "PERIODO", "TIPO_SUGERIDO", "CODIGO", "EVENTO", "REFERENCIA", "VALOR"]
    for c in cols_order:
        if c not in df.columns: df[c] = ""
    df = df[cols_order]

    with pd.ExcelWriter(path, engine='xlsxwriter') as writer:
        df.to_excel(writer, index=False, sheet_name='Dados')
        ws = writer.sheets['Dados']
        wb = writer.book
        
        # Formatação de Cabeçalho mais bonita
        header_format = wb.add_format({
            'bold': True, 'text_wrap': True, 'valign': 'top',
            'fg_color': '#4F46E5', 'font_color': 'white', 'border': 1
        })
        for col_num, value in enumerate(df.columns.values):
            ws.write(0, col_num, value, header_format)
            
        # Formatação de Moeda
        fmt_currency = wb.add_format({'num_format': 'R$ #,##0.00'})
        
        # Ajuste inteligente das larguras das colunas
        ws.set_column('A:A', 25) # ARQUIVO
        ws.set_column('B:B', 20) # CNPJ
        ws.set_column('C:C', 40) # NOME_EMPRESA
        ws.set_column('D:D', 30) # SETOR
        ws.set_column('E:E', 15) # PERIODO
        ws.set_column('F:F', 18) # TIPO_SUGERIDO
        ws.set_column('G:G', 12) # CODIGO
        ws.set_column('H:H', 40) # EVENTO
        ws.set_column('I:I', 15) # REFERENCIA
        ws.set_column('J:J', 20, fmt_currency) # VALOR
        
        ws.autofilter(0, 0, len(df), len(df.columns) - 1)

    upload_to_supabase(path, output_filename)

    return jsonify({'success': True, 'filename': output_filename})

@app.route('/download/<filename>')
def download_file(filename): 
    if supabase:
        try:
            # Puxa o link assinado para download no Supabase (dura 60 seg)
            res = supabase.storage.from_(SUPABASE_BUCKET).create_signed_url(filename, 60)
            if res and "signedURL" in res:
                # Opcional: Você pode baixar pra a memoria e enviar o binário, 
                # ou apenas redirecionar o usuário (Redirecionar é muito mais rápido)
                from flask import redirect
                return redirect(res["signedURL"])
        except Exception as e:
            print(f"Erro Supabase Download: {e}")
            pass
    
    # Fallback caso falhe ou Supabase não esteja configurado
    return send_from_directory(OUTPUT_FOLDER, filename, as_attachment=True)

@app.route('/list-files')
def list_files():
    files_data = []

    # 1. Tenta listar diretamente do Supabase
    if supabase:
        try:
            res = supabase.storage.from_(SUPABASE_BUCKET).list()
            if isinstance(res, list):
                from dateutil import parser
                # Filtra apenas arquivos válidos (ignora "arquivos" vazios ou a pasta placeholder .emptyFolderPlaceholder)
                valid_files = [f for f in res if float(f.get("metadata", {}).get("size", 0)) > 0 or f.get("name")]
                
                # Ordena pelos mais recentes
                valid_files.sort(key=lambda x: x.get("updated_at", x.get("created_at")), reverse=True)
                
                for f in valid_files:
                    name = f.get("name")
                    if name == ".emptyFolderPlaceholder": continue # Ignora pastas placeholder
                    
                    raw_date = f.get("updated_at", f.get("created_at"))
                    try:
                        dt_obj = parser.isoparse(raw_date)
                        dt_str = dt_obj.strftime('%d/%m/%Y %H:%M:%S')
                    except:
                        dt_str = "Data Desconhecida"
                        
                    files_data.append({'name': name, 'date': dt_str})
                
                return jsonify(files_data)
        except Exception as e:
            print(f"Erro Supabase Listagem: {e}")
            pass

    # 2. Fallback local (Caso sem credenciais ou falhe a rede)
    if os.path.exists(OUTPUT_FOLDER):
        files = [f for f in os.listdir(OUTPUT_FOLDER) if os.path.isfile(os.path.join(OUTPUT_FOLDER, f))]
        files.sort(key=lambda x: os.path.getmtime(os.path.join(OUTPUT_FOLDER, x)), reverse=True)
        for f in files:
            ts = os.path.getmtime(os.path.join(OUTPUT_FOLDER, f))
            dt = datetime.datetime.fromtimestamp(ts).strftime('%d/%m/%Y %H:%M:%S')
            files_data.append({'name': f, 'date': dt})
    return jsonify(files_data)

if __name__ == '__main__':
    from waitress import serve
    # O aaPanel vai passar a porta configurada no painel aqui
    port = int(os.environ.get("PORT", 8090)) 
    print(f"Iniciando servidor na porta {port}...")
    serve(app, host='0.0.0.0', port=port)