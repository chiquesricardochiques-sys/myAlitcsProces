package subscriptions

import (
	"context"
	"database/sql"
	"strings"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

const tabela = "assinaturas"

const colunas = `id, COALESCE(nome, ''), COALESCE(fornecedor, ''), COALESCE(categoria, ''), valor, periodicidade, DATE_FORMAT(data_inicio, '%Y-%m-%d'), DATE_FORMAT(proxima_renovacao, '%Y-%m-%d'), renovacao_automatica, DATE_FORMAT(data_cancelamento, '%Y-%m-%d'), status, COALESCE(observacoes, ''), criado_em, atualizado_em`

// Colunas permitidas como filtro na listagem (?coluna=valor).
var colunasFiltraveis = []string{"categoria", "periodicidade", "status"}

type scanner interface {
	Scan(dest ...any) error
}

func escanear(sc scanner) (Assinatura, error) {
	var p Assinatura
	var tDataInicio sql.NullString
	var tProximaRenovacao sql.NullString
	var tDataCancelamento sql.NullString
	if err := sc.Scan(&p.ID, &p.Nome, &p.Fornecedor, &p.Categoria, &p.Valor, &p.Periodicidade, &tDataInicio, &tProximaRenovacao, &p.RenovacaoAutomatica, &tDataCancelamento, &p.Status, &p.Observacoes, &p.CriadoEm, &p.AtualizadoEm); err != nil {
		return p, err
	}
	if tDataInicio.Valid {
		v := tDataInicio.String
		p.DataInicio = &v
	}
	if tProximaRenovacao.Valid {
		v := tProximaRenovacao.String
		p.ProximaRenovacao = &v
	}
	if tDataCancelamento.Valid {
		v := tDataCancelamento.String
		p.DataCancelamento = &v
	}
	p.ValorMensalEquivalente = round2(p.Valor * ocorrenciasAno[p.Periodicidade] / 12)
	return p, nil
}

func (r *Repository) Insert(ctx context.Context, in AssinaturaInput) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO assinaturas (nome, fornecedor, categoria, valor, periodicidade, data_inicio, proxima_renovacao, renovacao_automatica, data_cancelamento, status, observacoes) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.Nome, in.Fornecedor, in.Categoria, in.Valor, in.Periodicidade, in.DataInicio, in.ProximaRenovacao, in.RenovacaoAutomatica, in.DataCancelamento, in.Status, in.Observacoes)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) Update(ctx context.Context, id int64, in AssinaturaInput) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE assinaturas SET nome = ?, fornecedor = ?, categoria = ?, valor = ?, periodicidade = ?, data_inicio = ?, proxima_renovacao = ?, renovacao_automatica = ?, data_cancelamento = ?, status = ?, observacoes = ? WHERE id = ?`,
		in.Nome, in.Fornecedor, in.Categoria, in.Valor, in.Periodicidade, in.DataInicio, in.ProximaRenovacao, in.RenovacaoAutomatica, in.DataCancelamento, in.Status, in.Observacoes, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n > 0 {
		return true, nil
	}
	// MySQL devolve 0 linhas afetadas quando nada mudou; confirma se o registro existe.
	var x int
	err = r.db.QueryRowContext(ctx, `SELECT 1 FROM assinaturas WHERE id = ?`, id).Scan(&x)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func (r *Repository) ListAll(ctx context.Context, filtros map[string]string) ([]Assinatura, error) {
	query := "SELECT " + colunas + " FROM " + tabela
	conds := []string{}
	args := []any{}
	for _, col := range colunasFiltraveis {
		if v := filtros[col]; v != "" {
			conds = append(conds, col+" = ?")
			args = append(args, v)
		}
	}
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY nome ASC"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Assinatura{}
	for rows.Next() {
		p, err := escanear(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*Assinatura, error) {
	row := r.db.QueryRowContext(ctx, "SELECT "+colunas+" FROM "+tabela+" WHERE id = ?", id)
	p, err := escanear(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) (bool, error) {
	res, err := r.db.ExecContext(ctx, "DELETE FROM "+tabela+" WHERE id = ?", id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
