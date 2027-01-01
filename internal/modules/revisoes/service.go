package revisoes

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
)

type Entrada struct {
	Titulo     string   `json:"titulo"`
	Data       string   `json:"data"`
	InicioMin  int      `json:"inicio_min"`
	DuracaoMin int      `json:"duracao_min"`
	Plugins    []string `json:"plugins"` // slugs, na ordem em que vão ser vistos
}

// O que a pessoa viu num plugin.
type Olhar struct {
	Visto    bool              `json:"visto"`
	Uso      string            `json:"uso"`      // bem | pouco | nao | "" (ainda não disse)
	Anotacao string            `json:"anotacao"` // como ele se comporta
	Mudar    string            `json:"mudar"`
	Relacoes map[string]string `json:"relacoes"` // slug do outro plugin -> certa | mais | menos | nao | falta
}

type PluginVisto struct {
	Plugin string `json:"plugin"`
	Olhar
}

type Revisao struct {
	ID         uint64        `json:"id"`
	Titulo     string        `json:"titulo"`
	Data       string        `json:"data"`
	InicioMin  int           `json:"inicio_min"`
	DuracaoMin int           `json:"duracao_min"`
	Conclusao  string        `json:"conclusao"`
	FeitaEm    string        `json:"feita_em"` // vazio = ainda não terminou
	Plugins    []PluginVisto `json:"plugins"`
}

type Fim struct {
	Conclusao string `json:"conclusao"`
	Feita     bool   `json:"feita"`
}

var (
	usos     = map[string]bool{"": true, "bem": true, "pouco": true, "nao": true}
	opinioes = map[string]bool{"certa": true, "mais": true, "menos": true, "nao": true, "falta": true}
)

type Service struct{ db *sql.DB }

func NewService(db *sql.DB) *Service { return &Service{db: db} }

func erro(err error) error {
	if err != nil && strings.Contains(err.Error(), "Error 1146") {
		return &httpx.Erro{Status: 503, Msg: "falta rodar o 6-revisoes.sql no banco"}
	}
	return err
}

func (s *Service) emTx(ctx context.Context, f func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return erro(err)
	}
	return tx.Commit()
}

// Confere e devolve os slugs que existem de verdade na tabela plugins.
func (s *Service) conhecidos(ctx context.Context) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT slug FROM plugins`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]bool{}
	for rows.Next() {
		var x string
		if err := rows.Scan(&x); err != nil {
			return nil, err
		}
		m[x] = true
	}
	return m, rows.Err()
}

func (e *Entrada) conferir(existe map[string]bool) error {
	e.Titulo = strings.Join(strings.Fields(e.Titulo), " ")
	if e.Titulo == "" {
		e.Titulo = "Revisão dos plugins"
	}
	if len([]rune(e.Titulo)) > 120 {
		return httpx.Invalido("o nome vai até 120 letras")
	}
	if _, ok := horarios.Parse(e.Data); !ok {
		return httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	if e.InicioMin < 0 || e.DuracaoMin < 15 || e.InicioMin+e.DuracaoMin > 24*60 {
		return httpx.Invalido("horário inválido: precisa durar 15 minutos ou mais e terminar no mesmo dia")
	}
	if len(e.Plugins) == 0 {
		return httpx.Invalido("escolha pelo menos um plugin")
	}
	ja := map[string]bool{}
	for _, p := range e.Plugins {
		if !existe[p] || ja[p] {
			return httpx.Invalido(fmt.Sprintf("plugin desconhecido ou repetido: %s", p))
		}
		ja[p] = true
	}
	return nil
}

// Listar devolve tudo, com as anotações: são poucas linhas por ano, e a tela compara uma revisão com a outra.
func (s *Service) Listar(ctx context.Context) ([]Revisao, error) {
	out, onde := []Revisao{}, map[uint64]int{}
	err := s.ler(ctx, `SELECT id, titulo, DATE_FORMAT(data, '%Y-%m-%d'), inicio_min, duracao_min, conclusao, COALESCE(DATE_FORMAT(feita_em, '%Y-%m-%d'), '')
		FROM rp_revisoes ORDER BY data, inicio_min, id`, func(r *sql.Rows) error {
		x := Revisao{Plugins: []PluginVisto{}}
		err := r.Scan(&x.ID, &x.Titulo, &x.Data, &x.InicioMin, &x.DuracaoMin, &x.Conclusao, &x.FeitaEm)
		onde[x.ID] = len(out)
		out = append(out, x)
		return err
	})
	if err != nil {
		return nil, err
	}
	err = s.ler(ctx, `SELECT revisao_id, plugin, visto, COALESCE(uso, ''), anotacao, mudar FROM rp_plugins ORDER BY revisao_id, ordem, plugin`, func(r *sql.Rows) error {
		var id uint64
		p := PluginVisto{Olhar: Olhar{Relacoes: map[string]string{}}}
		err := r.Scan(&id, &p.Plugin, &p.Visto, &p.Uso, &p.Anotacao, &p.Mudar)
		if i, ok := onde[id]; ok {
			out[i].Plugins = append(out[i].Plugins, p)
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	err = s.ler(ctx, `SELECT revisao_id, origem, destino, opiniao FROM rp_relacoes`, func(r *sql.Rows) error {
		var id uint64
		var de, para, op string
		err := r.Scan(&id, &de, &para, &op)
		if i, ok := onde[id]; ok {
			for _, p := range out[i].Plugins {
				if p.Plugin == de {
					p.Relacoes[para] = op
				}
			}
		}
		return err
	})
	return out, err
}

func (s *Service) ler(ctx context.Context, q string, f func(*sql.Rows) error) error {
	rows, err := s.db.QueryContext(ctx, q)
	if err != nil {
		return erro(err)
	}
	defer rows.Close()
	for rows.Next() {
		if err := f(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (s *Service) Criar(ctx context.Context, l []Entrada) ([]uint64, error) {
	if len(l) == 0 || len(l) > 60 {
		return nil, httpx.Invalido("mande de 1 a 60 revisões por vez")
	}
	existe, err := s.conhecidos(ctx)
	if err != nil {
		return nil, err
	}
	for i := range l {
		if err := l[i].conferir(existe); err != nil {
			return nil, err
		}
	}
	ids := []uint64{}
	return ids, s.emTx(ctx, func(tx *sql.Tx) error {
		for _, e := range l {
			r, err := tx.ExecContext(ctx, `INSERT INTO rp_revisoes (titulo, data, inicio_min, duracao_min) VALUES (?, ?, ?, ?)`, e.Titulo, e.Data, e.InicioMin, e.DuracaoMin)
			if err != nil {
				return err
			}
			n, err := r.LastInsertId()
			if err != nil {
				return err
			}
			if err := porPlugins(ctx, tx, uint64(n), e.Plugins); err != nil {
				return err
			}
			ids = append(ids, uint64(n))
		}
		return nil
	})
}

func porPlugins(ctx context.Context, tx *sql.Tx, id uint64, l []string) error {
	for i, p := range l { // quem já estava só muda de lugar: as anotações ficam
		if _, err := tx.ExecContext(ctx, `INSERT INTO rp_plugins (revisao_id, plugin, ordem) VALUES (?, ?, ?) ON DUPLICATE KEY UPDATE ordem = VALUES(ordem)`, id, p, i+1); err != nil {
			return err
		}
	}
	return nil
}

func existeRevisao(ctx context.Context, tx *sql.Tx, id uint64) error {
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM rp_revisoes WHERE id = ?`, id).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return &httpx.Erro{Status: 404, Msg: "revisão não encontrada"}
	}
	return nil
}

// Atualizar muda data, hora e a lista. Plugin que sai da lista leva as anotações dele nesta revisão.
func (s *Service) Atualizar(ctx context.Context, id uint64, e Entrada) error {
	existe, err := s.conhecidos(ctx)
	if err != nil {
		return err
	}
	if err := e.conferir(existe); err != nil {
		return err
	}
	return s.emTx(ctx, func(tx *sql.Tx) error {
		if err := existeRevisao(ctx, tx, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE rp_revisoes SET titulo = ?, data = ?, inicio_min = ?, duracao_min = ? WHERE id = ?`, e.Titulo, e.Data, e.InicioMin, e.DuracaoMin, id); err != nil {
			return err
		}
		args := []any{id}
		for _, p := range e.Plugins {
			args = append(args, p)
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM rp_plugins WHERE revisao_id = ? AND plugin NOT IN (?`+strings.Repeat(", ?", len(e.Plugins)-1)+`)`, args...); err != nil {
			return err
		}
		return porPlugins(ctx, tx, id, e.Plugins)
	})
}

func (s *Service) Excluir(ctx context.Context, id uint64) error {
	return s.emTx(ctx, func(tx *sql.Tx) error {
		if err := existeRevisao(ctx, tx, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM rp_revisoes WHERE id = ?`, id)
		return err
	})
}

func (s *Service) Anotar(ctx context.Context, id uint64, slug string, in Olhar) error {
	if !usos[in.Uso] {
		return httpx.Invalido("uso inválido")
	}
	if len([]rune(in.Anotacao)) > 2000 {
		return httpx.Invalido("a anotação vai até 2000 letras")
	}
	if len([]rune(in.Mudar)) > 1000 {
		return httpx.Invalido("o que mudar vai até 1000 letras")
	}
	existe, err := s.conhecidos(ctx)
	if err != nil {
		return err
	}
	for p, op := range in.Relacoes {
		if !existe[p] || p == slug || !opinioes[op] {
			return httpx.Invalido("relação inválida: " + p)
		}
	}
	return s.emTx(ctx, func(tx *sql.Tx) error {
		// segura a linha: dois salvamentos seguidos não se misturam
		var x int
		if err := tx.QueryRowContext(ctx, `SELECT 1 FROM rp_plugins WHERE revisao_id = ? AND plugin = ? FOR UPDATE`, id, slug).Scan(&x); err == sql.ErrNoRows {
			return httpx.NaoEncontrado("plugin nesta revisão")
		} else if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE rp_plugins SET visto = ?, uso = NULLIF(?, ''), anotacao = ?, mudar = ? WHERE revisao_id = ? AND plugin = ?`,
			in.Visto, in.Uso, in.Anotacao, in.Mudar, id, slug); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM rp_relacoes WHERE revisao_id = ? AND origem = ?`, id, slug); err != nil {
			return err
		}
		for p, op := range in.Relacoes {
			if _, err := tx.ExecContext(ctx, `INSERT INTO rp_relacoes (revisao_id, origem, destino, opiniao) VALUES (?, ?, ?, ?)`, id, slug, p, op); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) Terminar(ctx context.Context, id uint64, in Fim) error {
	in.Conclusao = strings.TrimSpace(in.Conclusao)
	if len([]rune(in.Conclusao)) > 2000 {
		return httpx.Invalido("a conclusão vai até 2000 letras")
	}
	return s.emTx(ctx, func(tx *sql.Tx) error {
		if err := existeRevisao(ctx, tx, id); err != nil {
			return err
		}
		// quem edita a conclusão depois não muda o dia em que terminou
		_, err := tx.ExecContext(ctx, `UPDATE rp_revisoes SET conclusao = ?, feita_em = IF(?, COALESCE(feita_em, ?), NULL) WHERE id = ?`, in.Conclusao, in.Feita, horarios.Hoje(), id)
		return err
	})
}
