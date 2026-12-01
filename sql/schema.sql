CREATE DATABASE IF NOT EXISTS projects_api CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE projects_api;

CREATE TABLE IF NOT EXISTS projetos (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    nome         VARCHAR(150)    NOT NULL,
    descricao    TEXT            NULL,
    status       VARCHAR(30)     NOT NULL DEFAULT 'ativo',
    criado_em    TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    atualizado_em TIMESTAMP      NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id)
) ENGINE=InnoDB;
