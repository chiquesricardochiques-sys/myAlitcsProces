-- Agenda: cabeçalho, registros e rotinas.
-- Só acrescenta. Nada do que existe é apagado nem muda de sentido.
-- Faça uma cópia do banco antes e rode uma vez só.

-- 1) O CABEÇALHO: a coisa grande, com o espaço dela na linha do tempo.
CREATE TABLE ag_planos (
  id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  titulo        VARCHAR(160) NOT NULL,
  objetivo      VARCHAR(255) NOT NULL DEFAULT '',
  categoria     VARCHAR(20)  NOT NULL DEFAULT 'outro',      -- as mesmas da agenda
  inicio        DATE NOT NULL,
  fim           DATE NULL,                                  -- vazio = sem data para acabar
  status        ENUM('ativo','pausado','concluido') NOT NULL DEFAULT 'ativo',
  tema_id       BIGINT UNSIGNED NULL UNIQUE,                -- liga a um estudo
  projeto_id    BIGINT UNSIGNED NULL UNIQUE,                -- liga a um projeto
  criado_em     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  atualizado_em TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT ck_plano_periodo CHECK (fim IS NULL OR fim >= inicio),
  CONSTRAINT fk_plano_tema    FOREIGN KEY (tema_id)    REFERENCES ap_temas(id) ON DELETE SET NULL,
  CONSTRAINT fk_plano_projeto FOREIGN KEY (projeto_id) REFERENCES projetos(id) ON DELETE SET NULL
) DEFAULT CHARSET=utf8mb4;

-- 2) OS REGISTROS: a tabela de compromissos de hoje, com 6 colunas a mais.
--    plano_id vazio = coisa solta. repete vazio = acontece uma vez, como hoje.
ALTER TABLE ag_compromissos
  ADD COLUMN plano_id    BIGINT UNSIGNED NULL,
  ADD COLUMN repete      ENUM('dia','semana','mes') NULL,
  ADD COLUMN dias_semana SET('dom','seg','ter','qua','qui','sex','sab') NULL,  -- 'ter,qui,sex'
  ADD COLUMN dia_mes     TINYINT UNSIGNED NULL,             -- 31 em mês curto = último dia
  ADD COLUMN vezes       SMALLINT UNSIGNED NULL,            -- para depois de N vezes
  ADD COLUMN sem_hora    TINYINT(1) NOT NULL DEFAULT 0,     -- só o dia importa
  ADD CONSTRAINT fk_compromisso_plano FOREIGN KEY (plano_id) REFERENCES ag_planos(id) ON DELETE CASCADE,
  ADD CONSTRAINT ck_compromisso_rotina CHECK (
    repete IS NULL OR (data IS NULL AND a_partir IS NOT NULL AND COALESCE(vezes, 1) > 0 AND (
      repete = 'dia'
      OR (repete = 'semana' AND COALESCE(dias_semana, '') <> '')
      OR (repete = 'mes'    AND COALESCE(dia_mes, 0) BETWEEN 1 AND 31))));

-- 3) O QUE ACONTECEU EM CADA DIA: ag_marcas (feito ou pulado) já serve, sem mudança.

-- Para desfazer (apaga os planos e o que estiver dentro deles):
-- DELETE FROM ag_compromissos WHERE plano_id IS NOT NULL OR repete IS NOT NULL;
-- ALTER TABLE ag_compromissos DROP FOREIGN KEY fk_compromisso_plano, DROP CONSTRAINT ck_compromisso_rotina,
--   DROP COLUMN plano_id, DROP COLUMN repete, DROP COLUMN dias_semana, DROP COLUMN dia_mes, DROP COLUMN vezes, DROP COLUMN sem_hora;
-- DROP TABLE ag_planos;
