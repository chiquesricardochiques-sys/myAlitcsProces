package analisevenda

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ---------------------------------------------------------------------------
// Banco
// ---------------------------------------------------------------------------

func (m *modulo) listarProjetos() ([]Projeto, error) {
	rows, err := m.db.Query(`
		SELECT id, nome, COALESCE(descricao, ''), COALESCE(status, ''), criado_em, atualizado_em
		FROM projetos
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]Projeto, 0)

	for rows.Next() {
		var p Projeto

		if err := rows.Scan(
			&p.ID, &p.Nome, &p.Descricao, &p.Status, &p.CriadoEm, &p.AtualizadoEm,
		); err != nil {
			return nil, err
		}

		lista = append(lista, p)
	}

	return lista, rows.Err()
}

func (m *modulo) buscarProjeto(id int64) (*Projeto, error) {
	var p Projeto

	err := m.db.QueryRow(`
		SELECT id, nome, COALESCE(descricao, ''), COALESCE(status, ''), criado_em, atualizado_em
		FROM projetos
		WHERE id = ?
		LIMIT 1
	`, id).Scan(&p.ID, &p.Nome, &p.Descricao, &p.Status, &p.CriadoEm, &p.AtualizadoEm)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrProjetoNaoEncontrado
	}
	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (m *modulo) listarAnalises(projetoID int64) ([]AnaliseVenda, error) {
	rows, err := m.db.Query(`
		SELECT id, projeto_id, criado_em, atualizado_em
		FROM analises_vendas
		WHERE projeto_id = ?
		ORDER BY id DESC
	`, projetoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lista := make([]AnaliseVenda, 0)

	for rows.Next() {
		var a AnaliseVenda

		if err := rows.Scan(&a.ID, &a.ProjetoID, &a.CriadoEm, &a.AtualizadoEm); err != nil {
			return nil, err
		}

		lista = append(lista, a)
	}

	return lista, rows.Err()
}

func (m *modulo) buscarAnalise(id int64) (*AnaliseVenda, error) {
	var a AnaliseVenda

	err := m.db.QueryRow(`
		SELECT id, projeto_id, criado_em, atualizado_em
		FROM analises_vendas
		WHERE id = ?
	`, id).Scan(&a.ID, &a.ProjetoID, &a.CriadoEm, &a.AtualizadoEm)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrAnaliseNaoEncontrada
	}
	if err != nil {
		return nil, err
	}

	return &a, nil
}

func (m *modulo) criarAnalise(projetoID int64) (*AnaliseVenda, error) {
	res, err := m.db.Exec(`INSERT INTO analises_vendas (projeto_id) VALUES (?)`, projetoID)
	if err != nil {
		return nil, traduzir(err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return m.buscarAnalise(id)
}

// ---------------------------------------------------------------------------
// HTTP
// ---------------------------------------------------------------------------

func (m *modulo) httpListarProjetos(c *gin.Context) {
	lista, err := m.listarProjetos()
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, lista)
}

func (m *modulo) httpBuscarProjeto(c *gin.Context) {
	id, err := lerID(c.Param("id"))
	if err != nil {
		responderErro(c, err)
		return
	}

	projeto, err := m.buscarProjeto(int64(id))
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, projeto)
}

func (m *modulo) httpListarAnalises(c *gin.Context) {
	id, err := lerID(c.Param("id"))
	if err != nil {
		responderErro(c, err)
		return
	}

	if _, err := m.buscarProjeto(int64(id)); err != nil {
		responderErro(c, err)
		return
	}

	lista, err := m.listarAnalises(int64(id))
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"dados": lista})
}

func (m *modulo) httpCriarAnalise(c *gin.Context) {
	id, err := lerID(c.Param("id"))
	if err != nil {
		responderErro(c, err)
		return
	}

	if _, err := m.buscarProjeto(int64(id)); err != nil {
		responderErro(c, err)
		return
	}

	analise, err := m.criarAnalise(int64(id))
	if err != nil {
		responderErro(c, err)
		return
	}

	c.JSON(http.StatusCreated, analise)
}