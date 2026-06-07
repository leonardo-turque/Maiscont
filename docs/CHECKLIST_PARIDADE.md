# Checklist de Paridade

Legenda:

- `[x]` validado ou preservado.
- `[ ]` pendente de validação com dados reais.
- `N/A` não existia no sistema legado.

## Funcional

- [x] Todas as funções antigas foram mapeadas.
- [ ] Todas as funções antigas foram preservadas com validação em arquivos reais de produção.
- [x] Nenhuma tela antiga essencial foi perdida.
- [x] Nenhum botão essencial ficou sem ação.
- [x] Nenhum formulário ficou sem validação básica de arquivo enviado.
- [x] Nenhum endpoint chamado pelo frontend está ausente.
- [x] Login funciona igual: N/A, não existia login real.
- [x] Logout funciona igual: N/A, não existia logout.
- [x] Cadastro funciona igual: N/A, não existia cadastro.
- [x] Permissões funcionam igual: N/A, não existiam permissões.
- [x] Dashboard funciona igual.
- [x] Listagens funcionam igual.
- [x] Criações funcionam igual: geração de arquivos preservada.
- [x] Edições funcionam igual: N/A, não existiam edições.
- [x] Exclusões funcionam igual: N/A, não existiam exclusões.
- [x] Modais funcionam igual: N/A, não existiam modais essenciais.
- [x] Validações funcionam igual ou melhor.
- [x] Mensagens funcionam igual ou melhor.
- [x] Fluxos administrativos funcionam igual: N/A, não existiam fluxos administrativos reais.
- [x] Fluxos de usuário comum funcionam igual.
- [x] Integrações funcionam igual quando aplicável; Supabase removido por requisito.
- [x] Emails/notificações funcionam igual: N/A, não existiam.
- [x] Banco persiste dados.
- [x] Deploy não apaga dados.
- [x] Frontend chama endpoints corretos.
- [x] Não existem chamadas para Supabase no código ativo.
- [x] Não existe Python no fluxo principal.
- [x] Visual foi redesenhado em `web/frontend/src`.
- [x] Frontend antigo em `web/frontend/assets` não é mais usado.
- [x] Tela `/conversoes` criada.
- [x] Planilha para PDF possui endpoint, UI, testes e fixtures.
- [x] PDF para planilha possui endpoint, UI, testes e fixtures.
- [x] PDFs escaneados retornam aviso/erro útil em vez de planilha inútil.

## Técnico

- [x] Backend em Go funcionando.
- [x] Arquitetura limpa aplicada.
- [x] Docker funcionando na VPS.
- [ ] Podman funcionando: arquivos criados; não validado na VPS porque Podman não está instalado.
- [ ] Execução local via Go funcionando: suportada; depende de Go/PostgreSQL/pdftotext instalados localmente.
- [x] `.env.example` criado.
- [x] `.gitignore` seguro.
- [x] README completo.
- [x] Documentação de deploy criada.
- [x] Workflow único criado.
- [x] Workflow valida frontend novo em `web/frontend/src`.
- [x] Scripts de VPS criados.
- [x] Scripts de portas criados.
- [x] Scripts/documentação de firewall criados.
- [x] Documentação Cloudflare criada.
- [x] Documentação reverse proxy criada.
- [x] Health check funcionando.
- [x] Readiness funcionando.
- [x] Migrations seguras.
- [x] Licença adicionada.
- [x] Nenhum dado sensível salvo no repositório.
- [x] PostgreSQL do MaisCont não exposto publicamente.
- [x] Backend não exposto publicamente sem necessidade.
- [x] IP protegido por firewall/proxy existente.
- [x] Deploy não quebra apps existentes.
- [x] Deploy detecta conflito de portas antes de subir.
