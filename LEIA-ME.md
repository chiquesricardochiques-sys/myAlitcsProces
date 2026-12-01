# Novos módulos da Projects API

1. Copie as pastas de `internal/modules/*` para dentro de `internal/modules/` do seu projeto.
2. Rode `sql/novos_modulos.sql` no seu banco (cria as 11 tabelas).
3. Atualize `internal/routes/routes.go` (imports + `Register`).
4. `go run ./cmd/api`

| Pasta (módulo)        | Rota base                 | Tabela               |
|-----------------------|---------------------------|----------------------|
| collaborators         | /api/collaborators        | colaboradores        |
| partnerships          | /api/partnerships         | parcerias            |
| sponsors              | /api/sponsors             | patrocinadores       |
| investors             | /api/investors            | investidores         |
| investments           | /api/investments          | investimentos        |
| accounts_receivable   | /api/accounts-receivable  | contas_receber       |
| accounts_payable      | /api/accounts-payable     | contas_pagar         |
| fixed_receivables     | /api/fixed-receivables    | recebimentos_fixos   |
| fixed_payables        | /api/fixed-payables       | pagamentos_fixos     |
| fixed_expenses        | /api/fixed-expenses       | despesas_fixas       |
| subscriptions         | /api/subscriptions        | assinaturas          |

Cada módulo: POST / , GET / , GET /:id , PUT /:id , DELETE /:id
Filtros na listagem: ?status=ativo (e outros por módulo).
