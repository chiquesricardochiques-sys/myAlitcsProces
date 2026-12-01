# Projects API (Go + Gin + MySQL)

## Estrutura
```
cmd/api/main.go                  -> inicia a aplicação
config/config.go                 -> lê o .env
database/mysql.go                -> conexão MySQL
internal/routes/routes.go        -> ROUTER GLOBAL (fora dos módulos)
internal/modules/projects/       -> módulo projects (arquivos direto no pacote)
    model.go  repository.go  service.go  controller.go  routes.go
sql/schema.sql                   -> criação do banco/tabela
```

## Rodar
```
mysql -u root -p < sql/schema.sql
# ajuste o .env
go mod tidy
go run ./cmd/api
```

## Rotas
| Método | Rota               | Função  |
|--------|--------------------|---------|
| POST   | /api/projects      | insert  |
| PUT    | /api/projects/:id  | update  |
| GET    | /api/projects      | list    |
| GET    | /api/projects/:id  | getById |

Exemplo:
```
curl -X POST localhost:8080/api/projects -H "Content-Type: application/json" \
  -d '{"nome":"Meu projeto","descricao":"teste"}'
```

## Novo módulo
Criar `internal/modules/<nome>/` com um `Register(api, db)` e adicionar uma linha em `internal/routes/routes.go`.
