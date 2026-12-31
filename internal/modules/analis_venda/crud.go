package analisevenda

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type scanner interface {
	Scan(dest ...any) error
}

type mensagens struct {
	Criado, Atualizado, Excluido string
}

// recurso é o CRUD de uma etapa (T = o que sai, I = o que entra).
type recurso[T any, I any] struct {
	db        *sql.DB
	tabela    string
	colunas   []string
	ler       func(scanner) (T, error)
	valores   func(*I) []any
	analiseID func(*I) uint64
	validar   func(*I) error
	msg       mensagens
}

func novoRecurso[T any, I any](
	db *sql.DB,
	tabela string,
	colunas []string,
	ler func(scanner) (T, error),
	valores func(*I) []any,
	analiseID func(*I) uint64,
	validar func(*I) error,
	msg mensagens,
) *recurso[T, I] {
	if len(valores(new(I))) != len(colunas) {
		panic("analisevenda: colunas e valores fora de sincronia em " + tabela)
	}

	return &recurso[T, I]{
		db: db, tabela: tabela, colunas: colunas,
		ler: ler, valores: valores, analiseID: analiseID,
		validar: validar, msg: msg,
	}
}

// ---------------------------------------------------------------------------
// Banco
// ---------------------------------------------------------------------------

func (r *recurso[T, I]) selecao() string {
	return "id, analise_venda_id, " + strings.Join(r.colunas, ", ") + ", criado_em, atualizado_em"
}

func (r *recurso[T, I]) inserir(analiseID uint64, in *I) (uint64, error) {
	cols, vals := preenchidos(r.colunas, r.valores(in))

	cols = append([]string{"analise_venda_id"}, cols...)
	vals = append([]any{analiseID}, vals...)

	marcas := strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ")

	res, err := r.db.Exec(
		"INSERT INTO "+r.tabela+" ("+strings.Join(cols, ", ")+") VALUES ("+marcas+")",
		vals...,
	)
	if err != nil {
		return 0, traduzir(err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return uint64(id), nil
}

func (r *recurso[T, I]) buscar(id uint64) (*T, error) {
	item, err := r.ler(r.db.QueryRow(
		"SELECT "+r.selecao()+" FROM "+r.tabela+" WHERE id = ?", id,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNaoEncontrado
	}
	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *recurso[T, I]) listar(analiseID uint64) ([]T, error) {
	rows, err := r.db.Query(
		"SELECT "+r.selecao()+" FROM "+r.tabela+" WHERE analise_venda_id = ? ORDER BY id DESC",
		analiseID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]T, 0)

	for rows.Next() {
		item, err := r.ler(rows)
		if err != nil {
			return nil, err
		}
		lista = append(lista, item)
	}

	return lista, rows.Err()
}

// porAnalise devolve o registro da etapa ou nil se ainda não existe.
func (r *recurso[T, I]) porAnalise(analiseID uint64) (*T, error) {
	item, err := r.ler(r.db.QueryRow(
		"SELECT "+r.selecao()+" FROM "+r.tabela+" WHERE analise_venda_id = ? ORDER BY id DESC LIMIT 1",
		analiseID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *recurso[T, I]) alterar(id uint64, in *I) error {
	cols, vals := preenchidos(r.colunas, r.valores(in))

	if len(cols) == 0 {
		return ErrDadosInvalidos
	}

	sets := make([]string, len(cols))
	for i, c := range cols {
		sets[i] = c + " = ?"
	}

	vals = append(vals, id)

	res, err := r.db.Exec(
		"UPDATE "+r.tabela+" SET "+strings.Join(sets, ", ")+" WHERE id = ?",
		vals...,
	)
	if err != nil {
		return traduzir(err)
	}

	// MySQL devolve 0 linhas quando nada mudou: confirma se o registro existe.
	if n, _ := res.RowsAffected(); n == 0 {
		_, err := r.buscar(id)
		return err
	}

	return nil
}

func (r *recurso[T, I]) apagar(id uint64) error {
	res, err := r.db.Exec("DELETE FROM "+r.tabela+" WHERE id = ?", id)
	if err != nil {
		return err
	}

	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNaoEncontrado
	}

	return nil
}

// ---------------------------------------------------------------------------
// HTTP
// ---------------------------------------------------------------------------

func (r *recurso[T, I]) checar(in *I) error {
	if r.validar == nil {
		return nil
	}
	return r.validar(in)
}

func (r *recurso[T, I]) Criar(c *gin.Context) {
	var in I

	if err := lerJSON(c, &in); err != nil {
		responderErro(c, err)
		return
	}

	analiseID := r.analiseID(&in)
	if analiseID == 0 {
		responderErro(c, ErrDadosInvalidos)
		return
	}

	if err := r.checar(&in); err != nil {
		responderErro(c, err)
		return
	}

	id, err := r.inserir(analiseID, &in)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id, "mensagem": r.msg.Criado})
}

func (r *recurso[T, I]) BuscarPorID(c *gin.Context) {
	id, err := lerID(c.Param("id"))
	if err != nil {
		responderErro(c, err)
		return
	}

	item, err := r.buscar(id)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": item})
}

func (r *recurso[T, I]) ListarPorAnalise(c *gin.Context) {
	analiseID, err := lerID(c.Param("analise_venda_id"))
	if err != nil {
		responderErro(c, err)
		return
	}

	lista, err := r.listar(analiseID)
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": lista})
}

func (r *recurso[T, I]) Atualizar(c *gin.Context) {
	id, err := lerID(c.Param("id"))
	if err != nil {
		responderErro(c, err)
		return
	}

	var in I

	if err := lerJSON(c, &in); err != nil {
		responderErro(c, err)
		return
	}

	if err := r.checar(&in); err != nil {
		responderErro(c, err)
		return
	}

	if err := r.alterar(id, &in); err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": r.msg.Atualizado})
}

func (r *recurso[T, I]) Excluir(c *gin.Context) {
	id, err := lerID(c.Param("id"))
	if err != nil {
		responderErro(c, err)
		return
	}

	if err := r.apagar(id); err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"mensagem": r.msg.Excluido})
}

func (r *recurso[T, I]) rotas(base *gin.RouterGroup, caminho string) {
	g := base.Group(caminho)

	g.POST("", r.Criar)
	g.GET("/analise/:analise_venda_id", r.ListarPorAnalise)
	g.GET("/:id", r.BuscarPorID)
	g.PUT("/:id", r.Atualizar)
	g.DELETE("/:id", r.Excluir)
}