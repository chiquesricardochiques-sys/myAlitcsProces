package frequencias

import (
	"context"
	"database/sql"
	"strings"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
)

type Entrada struct {
	Nome string `json:"nome"`
	Lado string `json:"lado"` // boa | ruim | vazio = nem uma nem outra
}

type Momento struct {
	ID      uint64 `json:"id"`
	Data    string `json:"data"`
	HoraMin *int   `json:"hora_min"`
	Nota    string `json:"nota"`
}

type Frequencia struct {
	ID uint64 `json:"id"`
	Entrada
	Momentos []Momento `json:"momentos"` // do mais novo para o mais velho
}

type Tudo struct {
	Frequencias []Frequencia      `json:"frequencias"`
	Habitos     map[uint64]string `json:"habitos"` // ajuda | derruba; fora daqui = ainda não disse
}

type Service struct{ db *sql.DB }

func NewService(db *sql.DB) *Service { return &Service{db: db} }

func erro(err error) error {
	if err != nil && strings.Contains(err.Error(), "Error 1146") {
		return &httpx.Erro{Status: 503, Msg: "falta rodar o 3-habitos-e-meu-dia.sql no banco"}
	}
	return err
}

func (s *Service) Listar(ctx context.Context) (*Tudo, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, nome, COALESCE(lado, '') FROM fr_frequencias ORDER BY id`)
	if err != nil {
		return nil, erro(err)
	}
	defer rows.Close()
	out, pos := []Frequencia{}, map[uint64]int{}
	for rows.Next() {
		f := Frequencia{Momentos: []Momento{}}
		if err := rows.Scan(&f.ID, &f.Nome, &f.Lado); err != nil {
			return nil, err
		}
		pos[f.ID] = len(out)
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	ms, err := s.db.QueryContext(ctx, `SELECT frequencia_id, id, DATE_FORMAT(data, '%Y-%m-%d'), hora_min, nota FROM fr_momentos ORDER BY data DESC, hora_min DESC, id DESC`)
	if err != nil {
		return nil, erro(err)
	}
	defer ms.Close()
	for ms.Next() {
		var f uint64
		var m Momento
		var hora sql.NullInt64
		if err := ms.Scan(&f, &m.ID, &m.Data, &hora, &m.Nota); err != nil {
			return nil, err
		}
		if hora.Valid {
			n := int(hora.Int64)
			m.HoraMin = &n
		}
		if i, ok := pos[f]; ok {
			out[i].Momentos = append(out[i].Momentos, m)
		}
	}
	if err := ms.Err(); err != nil {
		return nil, err
	}
	hs, err := s.db.QueryContext(ctx, `SELECT habito_id, efeito FROM fr_habitos`)
	if err != nil {
		return nil, erro(err)
	}
	defer hs.Close()
	habitos := map[uint64]string{}
	for hs.Next() {
		var id uint64
		var efeito string
		if err := hs.Scan(&id, &efeito); err != nil {
			return nil, err
		}
		habitos[id] = efeito
	}
	return &Tudo{out, habitos}, hs.Err()
}

// id 0 = nova.
func (s *Service) Gravar(ctx context.Context, id uint64, in Entrada) (uint64, error) {
	in.Nome = strings.Join(strings.Fields(in.Nome), " ")
	if in.Nome == "" || len([]rune(in.Nome)) > 40 {
		return 0, httpx.Invalido("diga qual é a frequência (até 40 letras)")
	}
	if in.Lado != "" && in.Lado != "boa" && in.Lado != "ruim" {
		return 0, httpx.Invalido("o lado é boa ou ruim")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM fr_frequencias WHERE nome = ? AND id <> ?`, in.Nome, id).Scan(&n); err != nil {
		return 0, erro(err)
	}
	if n > 0 {
		return 0, httpx.Conflito("você já tem uma frequência com esse nome")
	}
	if id == 0 {
		r, err := tx.ExecContext(ctx, `INSERT INTO fr_frequencias (nome, lado) VALUES (?, NULLIF(?, ''))`, in.Nome, in.Lado)
		if err != nil {
			return 0, err
		}
		novo, err := r.LastInsertId()
		if err != nil {
			return 0, err
		}
		return uint64(novo), tx.Commit()
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM fr_frequencias WHERE id = ?`, id).Scan(&n); err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, httpx.NaoEncontrado("frequência")
	}
	if _, err := tx.ExecContext(ctx, `UPDATE fr_frequencias SET nome = ?, lado = NULLIF(?, '') WHERE id = ?`, in.Nome, in.Lado, id); err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

// O hábito ajuda ou derruba? Vazio = tira a resposta.
func (s *Service) DizerEfeito(ctx context.Context, habito uint64, efeito string) error {
	if efeito != "" && efeito != "ajuda" && efeito != "derruba" {
		return httpx.Invalido("diga se ajuda ou derruba")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM hb_habitos WHERE id = ?`, habito).Scan(&n); err != nil {
		return erro(err)
	}
	if n == 0 {
		return httpx.NaoEncontrado("hábito")
	}
	var err error
	if efeito == "" {
		_, err = s.db.ExecContext(ctx, `DELETE FROM fr_habitos WHERE habito_id = ?`, habito)
	} else {
		_, err = s.db.ExecContext(ctx, `REPLACE INTO fr_habitos (habito_id, efeito) VALUES (?, ?)`, habito, efeito)
	}
	return erro(err)
}

func (s *Service) Anotar(ctx context.Context, id uint64, in Momento) (uint64, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM fr_frequencias WHERE id = ?`, id).Scan(&n); err != nil {
		return 0, erro(err)
	}
	if n == 0 {
		return 0, httpx.NaoEncontrado("frequência")
	}
	if _, ok := horarios.Parse(in.Data); !ok {
		return 0, httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	if in.Data > horarios.Hoje() {
		return 0, httpx.Invalido("esse dia ainda não chegou")
	}
	if in.HoraMin != nil && (*in.HoraMin < 0 || *in.HoraMin >= 1440) {
		return 0, httpx.Invalido("hora inválida")
	}
	in.Nota = strings.TrimSpace(in.Nota)
	if len([]rune(in.Nota)) > 500 {
		return 0, httpx.Invalido("o texto vai até 500 letras")
	}
	const campos = ` SET frequencia_id = ?, data = ?, hora_min = ?, nota = ?`
	if in.ID == 0 {
		r, err := s.db.ExecContext(ctx, `INSERT INTO fr_momentos`+campos, id, in.Data, in.HoraMin, in.Nota)
		if err != nil {
			return 0, err
		}
		novo, err := r.LastInsertId()
		return uint64(novo), err
	}
	// aqui a frequência também pode mudar: marcou a errada, troca
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM fr_momentos WHERE id = ?`, in.ID).Scan(&n); err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, httpx.NaoEncontrado("registro")
	}
	_, err := s.db.ExecContext(ctx, `UPDATE fr_momentos`+campos+` WHERE id = ?`, id, in.Data, in.HoraMin, in.Nota, in.ID)
	return in.ID, err
}

// tabela vem sempre do próprio código.
func (s *Service) Excluir(ctx context.Context, tabela string, id uint64, oque string) error {
	r, err := s.db.ExecContext(ctx, `DELETE FROM `+tabela+` WHERE id = ?`, id)
	if err != nil {
		return erro(err)
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return httpx.NaoEncontrado(oque)
	}
	return nil
}
