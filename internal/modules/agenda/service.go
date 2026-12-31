package agenda

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"gestor-api/internal/horarios"
	"gestor-api/internal/httpx"
	"gestor-api/internal/modules/painel"
)

type Service struct {
	db    *sql.DB
	agora func() time.Time
}

func NewService(db *sql.DB) *Service { return &Service{db: db, agora: time.Now} }

func (s *Service) hoje() string { return s.agora().Format("2006-01-02") }

// ---------- semana ----------

func (s *Service) Semana(ctx context.Context, de, ate string) (*Semana, error) {
	hoje := s.hoje()
	if de == "" {
		de = hoje
	}
	if _, ok := horarios.Parse(de); !ok {
		return nil, httpx.Invalido("data inicial inválida")
	}
	if ate == "" {
		ate = horarios.SomaDias(de, 6)
	}
	a, _ := horarios.Parse(de)
	b, ok := horarios.Parse(ate)
	if !ok || b.Before(a) || b.Sub(a).Hours() > 24*31 {
		return nil, httpx.Invalido("o período deve ter de 1 a 32 dias")
	}

	itens, err := horarios.Carregar(ctx, s.db, de, ate)
	if err != nil {
		return nil, err
	}
	// tarefas dos projetos que têm só o dia (sem hora)
	itens = append(itens, s.tarefasDosProjetos(ctx, de, ate)...)

	total := horarios.MarcarConflitos(itens)
	horarios.Ordenar(itens)

	sem := &Semana{Hoje: hoje, De: de, Ate: ate, Dias: []Dia{}, Conflitos: total}
	idx := map[string]int{}
	for d := a; !d.After(b); d = d.AddDate(0, 0, 1) {
		k := horarios.Fmt(d)
		idx[k] = len(sem.Dias)
		sem.Dias = append(sem.Dias, Dia{Data: k, Itens: []horarios.Item{}})
	}
	for _, it := range itens {
		i, ok := idx[it.Data]
		if !ok {
			continue
		}
		sem.Dias[i].Itens = append(sem.Dias[i].Itens, it)
		if it.Conflito {
			sem.Dias[i].Conflitos++
		}
	}
	return sem, nil
}

// Tarefas e prazos dos projetos ainda abertos, só com o dia. Não derruba a agenda se falhar.
func (s *Service) tarefasDosProjetos(ctx context.Context, de, ate string) []horarios.Item {
	rows, err := s.db.QueryContext(ctx, `
		SELECT r.id, r.titulo, r.status, p.id, p.nome, DATE_FORMAT(r.data_ref, '%Y-%m-%d')
		FROM registros r
		JOIN projetos p     ON p.id = r.projeto_id AND p.status = 'ativo'
		JOIN plugin_tipos t ON t.id = r.tipo_id AND t.privado = 0
		WHERE r.data_ref BETWEEN ? AND ?
		ORDER BY r.data_ref, r.id`, de, ate)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []horarios.Item
	for rows.Next() {
		var id, pid uint64
		var titulo, status, projeto, data string
		if rows.Scan(&id, &titulo, &status, &pid, &projeto, &data) != nil {
			continue
		}
		if !painel.Aberto(status) {
			continue
		}
		out = append(out, horarios.Item{
			Origem: horarios.OrigemProjetos, ID: id, Titulo: titulo, Sub: projeto, Data: data,
			InicioMin: -1, ProjetoID: pid,
		})
	}
	return out
}

// ---------- conflitos ----------

func (s *Service) Conflitos(ctx context.Context, c horarios.Candidato) ([]horarios.Item, error) {
	if _, ok := horarios.Parse(c.Data); !ok {
		return nil, httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	if c.InicioMin < 0 || c.InicioMin >= 24*60 || c.DuracaoMin < 5 || c.DuracaoMin > 24*60 || c.InicioMin+c.DuracaoMin > 24*60 {
		return nil, httpx.Invalido("horário inválido: precisa começar e terminar no mesmo dia")
	}
	l, err := horarios.Buscar(ctx, s.db, c)
	if l == nil {
		l = []horarios.Item{}
	}
	return l, err
}

// ---------- compromissos ----------

func valida(in *Entrada) error {
	in.Titulo = strings.TrimSpace(in.Titulo)
	in.Local = strings.TrimSpace(in.Local)
	in.Obs = strings.TrimSpace(in.Obs)
	if in.Titulo == "" || len(in.Titulo) > 160 {
		return httpx.Invalido("informe o título (até 160 letras)")
	}
	if len(in.Local) > 160 {
		return httpx.Invalido("local muito grande")
	}
	if in.Categoria == "" {
		in.Categoria = "outro"
	}
	if !Categorias[in.Categoria] {
		return httpx.Invalido("categoria inválida")
	}
	if _, ok := horarios.Parse(in.Data); !ok {
		return httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	if in.Ate != "" {
		if _, ok := horarios.Parse(in.Ate); !ok {
			return httpx.Invalido("data final inválida")
		}
		if in.Ate < in.Data {
			return httpx.Invalido("a data final vem antes do início")
		}
	}
	if in.InicioMin < 0 || in.InicioMin >= 24*60 {
		return httpx.Invalido("início fora do dia")
	}
	if in.DuracaoMin < 5 || in.DuracaoMin > 24*60 || in.InicioMin+in.DuracaoMin > 24*60 {
		return httpx.Invalido("duração de 5 minutos até o fim do dia")
	}
	return nil
}

func (s *Service) checar(ctx context.Context, in Entrada, ignorarID uint64) error {
	if in.Forcar {
		return nil
	}
	l, err := horarios.Buscar(ctx, s.db, horarios.Candidato{
		Data: in.Data, Repete: in.Repete, Ate: in.Ate, InicioMin: in.InicioMin, DuracaoMin: in.DuracaoMin,
		IgnorarOrigem: horarios.OrigemAgenda, IgnorarID: ignorarID,
	})
	if err != nil {
		return err
	}
	if len(l) > 0 {
		return horarios.ErroConflito(l)
	}
	return nil
}

func (s *Service) Criar(ctx context.Context, in Entrada) (uint64, error) {
	if err := valida(&in); err != nil {
		return 0, err
	}
	if err := s.checar(ctx, in, 0); err != nil {
		return 0, err
	}
	return s.inserir(ctx, in)
}

func (s *Service) Atualizar(ctx context.Context, id uint64, in Entrada) error {
	if err := valida(&in); err != nil {
		return err
	}
	ok, err := s.existe(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.NaoEncontrado("compromisso")
	}
	if err := s.checar(ctx, in, id); err != nil {
		return err
	}
	return s.gravar(ctx, id, in)
}

func (s *Service) Excluir(ctx context.Context, id uint64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM ag_compromissos WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return httpx.NaoEncontrado("compromisso")
	}
	return nil
}

func (s *Service) Obter(ctx context.Context, id uint64) (*Compromisso, error) {
	var c Compromisso
	var dow int
	var data, apartir, ate string
	var obs sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT id, titulo, categoria, local, obs, obrigatorio,
		       COALESCE(DATE_FORMAT(data, '%Y-%m-%d'), ''), COALESCE(dia_semana, 255),
		       COALESCE(DATE_FORMAT(a_partir, '%Y-%m-%d'), ''), COALESCE(DATE_FORMAT(ate, '%Y-%m-%d'), ''),
		       inicio_min, duracao_min
		FROM ag_compromissos WHERE id = ?`, id).
		Scan(&c.ID, &c.Titulo, &c.Categoria, &c.Local, &obs, &c.Obrigatorio, &data, &dow, &apartir, &ate, &c.InicioMin, &c.DuracaoMin)
	if err == sql.ErrNoRows {
		return nil, httpx.NaoEncontrado("compromisso")
	}
	if err != nil {
		return nil, err
	}
	c.Obs = obs.String
	c.Repete = dow != 255
	c.Data = data
	if c.Repete {
		c.Data = apartir
	}
	c.Ate = ate
	return &c, nil
}

func (s *Service) existe(ctx context.Context, id uint64) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ag_compromissos WHERE id = ?`, id).Scan(&n)
	return n > 0, err
}

// Como o banco guarda: um dia (data) ou toda semana (dia_semana + a_partir).
func colunas(in Entrada) (data, dow, apartir, ate any) {
	if in.Ate != "" {
		ate = in.Ate
	}
	if in.Repete {
		t, _ := horarios.Parse(in.Data)
		return nil, int(t.Weekday()), in.Data, ate
	}
	return in.Data, nil, nil, nil
}

func (s *Service) inserir(ctx context.Context, in Entrada) (uint64, error) {
	d, w, a, f := colunas(in)
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO ag_compromissos (titulo, categoria, local, obs, obrigatorio, data, dia_semana, a_partir, ate, inicio_min, duracao_min)
		VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?, ?, ?)`,
		in.Titulo, in.Categoria, in.Local, in.Obs, in.Obrigatorio, d, w, a, f, in.InicioMin, in.DuracaoMin)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint64(id), err
}

func (s *Service) gravar(ctx context.Context, id uint64, in Entrada) error {
	d, w, a, f := colunas(in)
	_, err := s.db.ExecContext(ctx, `
		UPDATE ag_compromissos SET titulo = ?, categoria = ?, local = ?, obs = NULLIF(?, ''), obrigatorio = ?,
		       data = ?, dia_semana = ?, a_partir = ?, ate = ?, inicio_min = ?, duracao_min = ? WHERE id = ?`,
		in.Titulo, in.Categoria, in.Local, in.Obs, in.Obrigatorio, d, w, a, f, in.InicioMin, in.DuracaoMin, id)
	return err
}

// Marca um dia do compromisso como feito/pulado, ou desfaz.
func (s *Service) Marcar(ctx context.Context, id uint64, in MarcaEntrada) error {
	if _, ok := horarios.Parse(in.Data); !ok {
		return httpx.Invalido("data inválida (use AAAA-MM-DD)")
	}
	if in.Estado != "" && in.Estado != "feito" && in.Estado != "pulado" {
		return httpx.Invalido("estado deve ser feito, pulado ou vazio")
	}
	c, err := s.Obter(ctx, id)
	if err != nil {
		return err
	}
	rg := horarios.Regra{Data: c.Data, DiaSemana: -1, Ate: c.Ate}
	if c.Repete {
		t, _ := horarios.Parse(c.Data)
		rg = horarios.Regra{DiaSemana: int(t.Weekday()), APartir: c.Data, Ate: c.Ate}
	}
	if len(horarios.Expandir(rg, in.Data, in.Data)) == 0 {
		return httpx.Invalido("este compromisso não acontece nesse dia")
	}
	if in.Estado == "" {
		_, err = s.db.ExecContext(ctx, `DELETE FROM ag_marcas WHERE compromisso_id = ? AND data = ?`, id, in.Data)
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO ag_marcas (compromisso_id, data, estado) VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE estado = VALUES(estado)`, id, in.Data, in.Estado)
	return err
}
