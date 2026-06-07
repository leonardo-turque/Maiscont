# GitLab para GitHub

Fluxo esperado:

```txt
VS Code -> GitLab -> GitHub -> GitHub Actions -> VPS
```

## Mirror

1. Crie um repositório no GitHub.
2. Crie um token GitHub com permissão de escrita no repositório.
3. No GitLab, acesse `Settings > Repository > Mirroring repositories`.
4. Adicione URL do GitHub com token.
5. Escolha push mirror e branch principal.
6. Faça um commit pelo VS Code e confirme que o GitHub recebeu.
7. Verifique a execução em `Actions` no GitHub.

Mantenha a branch principal com o mesmo nome configurado no workflow (`main` ou `master`).
