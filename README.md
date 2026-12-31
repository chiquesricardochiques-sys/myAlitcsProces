# gestor-api (v2)

API Go (gin + MySQL) do **My Life**: projetos no centro e **20 plugins completos** definidos por dados.

## Rodar

```bash
# 1) banco: rode, nesta ordem, no MySQL
#    01_reset.sql  →  02_estrutura.sql  →  03_seed.sql
#    (o 01 APAGA todas as tabelas do banco: faça backup antes)

# 2) API
cp .env.example .env      # ajuste DB_HOST, DB_USER, DB_PASS, DB_NAME
go mod tidy               # baixa gin e mysql e gera o go.sum
go run ./cmd/api
```

Teste: `curl http://localhost:8080/health` e `curl http://localhost:8080/api/inicio`.

> Se usar `DB_DSN`, ele precisa ter `parseTime=true` e `clientFoundRows=true`.

## Como funciona

Um plugin **não tem tabela própria**: é uma definição no banco.

| Tabela | O que define |
|---|---|
| `plugin_tipos` | os 3 níveis (ex.: Conta › Lançamento › Parcela) e seus status |
| `plugin_campos` | os campos de cada nível (o formulário do app nasce daqui) |
| `plugin_indicadores` | os números da tela (contagem, soma, média, %) |
| `plugin_eventos` | o que o plugin avisa (ex.: `vendas.venda_fechada`) |
| `gatilhos` | o que outro plugin faz quando recebe o aviso (22 prontos) |
| `registros` | todo o conteúdo do usuário, de todos os plugins |

Módulos Go: `core` (projetos, jornada, catálogo, histórico), `registros` (CRUD e indicadores dos 20 plugins, emite os avisos), `automacao` (aplica os gatilhos).

**Gatilhos**: só criam *sugestões* (`sugerido`) ou valores *previstos* (`previsto`) em plugins ligados ao projeto, ou avançam a etapa. Nunca apagam nem alteram o que a pessoa escreveu. Sugestões não disparam eventos, então não existe cadeia infinita: só ao aceitar (`POST /registros/:id/aceitar`) o registro passa a valer e avisa os outros.

Conteúdo de tipos `privado` (Inteligência Emocional) nunca sai no aviso: só o fato de que aconteceu.

## Rotas (`/api`)

| Método | Rota | O que faz |
|---|---|---|
| GET | `/inicio` | Capa: etapas + plugins + relações com % + projetos |
| GET | `/jornada/etapas` | Etapas |
| GET | `/plugins` · `/plugins/:slug` | Catálogo · plugin + relacionados com % |
| GET/POST | `/projetos` | Lista · cria `{nome, descricao, plugins:[slug]}` |
| GET/PUT/DELETE | `/projetos/:id` | Projeto completo · edita · exclui |
| PUT | `/projetos/:id/etapa` | Muda a etapa |
| POST/DELETE | `/projetos/:id/plugins/:slug` | Liga · desliga plugin |
| GET | `/projetos/:id/plugins/:slug` | **Tela inteira do plugin** (tipos, campos, indicadores, registros, relações, avisos) |
| POST | `/projetos/:id/plugins/:slug/registros` | Cria `{tipo, pai_id?, titulo?, status?, campos:{...}}` |
| PUT | `/registros/:id` | Edita `{titulo?, status?, campos?}` (mudar status dispara avisos) |
| POST | `/registros/:id/aceitar` | Aceita uma sugestão ou valor previsto |
| DELETE | `/registros/:id` | Exclui (ou dispensa uma sugestão) |
| GET | `/projetos/:id/pendentes` | Sugestões e previstos aguardando a pessoa |
| GET | `/projetos/:id/eventos` | Histórico |
| GET | `/gatilhos` | Os gatilhos ativos |

Erros vêm como `{ "erro": "mensagem" }`.

## Limites conhecidos

- Eventos que dependem do relógio (`conta_vencendo`, `prazo_estourado`, `rotina_atrasada`, `entrega_atrasada`) disparam quando a pessoa muda o status para esse valor. Não existe agendador automático ainda.
- `go test ./...` roda os testes de validação dos campos (não precisam de banco).

## Aparelho de aprendizado (módulo `aprendizado`)

Ferramenta separada, no mesmo servidor. Tabelas `ap_*` (rode `04_aprendizado.sql`, e `05_aprendizado_seed.sql` se quiser os 2 temas de exemplo).
Um tema pode ser ligado a um projeto (`projeto_id`); sem projeto ele vive sozinho.

Rotas em `/api/aprender`: `resumo`, `temas` (`?projeto_id=`), `temas/:id` (GET/PUT/DELETE), `temas/:id/perguntas`,
`temas/:id/blocos`, `blocos/:id`, `blocos/:id/topicos`, `topicos/:id`, `topicos/:id/itens`, `itens/:id`,
`temas/:id/encontros/:tipo` (PUT remarca) e `.../concluir` (POST), `temas/:id/sessoes`, `grade` (GET `?de=&ate=`, POST), `grade/:id` (PUT/DELETE), `grade/:id/marcar`.

O servidor calcula progresso, próximo passo, encontros atrasados, "para depois" (peso < 40), bloco semanal (vez do tópico, reinício toda segunda) e sequência de dias.
Testes das regras: `go test ./internal/modules/aprendizado/`.
