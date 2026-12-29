# Go Backend

[![Testes](https://github.com/caiquemiranda/go-backend/actions/workflows/testes.yml/badge.svg)](https://github.com/caiquemiranda/go-backend/actions/workflows/testes.yml)

Trilha de 15 projetos de backend em Go, de um servidor HTTP com a biblioteca padrão a uma API com arquitetura hexagonal. Cada pasta é um projeto independente.

## Por onde começar

| Quero ver | Vá para |
|---|---|
| Uma API organizada em camadas | [app14](app14) |
| Login, tokens JWT e perfis de acesso | [app10](app10) |
| Arquitetura hexagonal | [app15](app15) |
| Testes unitários e de integração | [app13](app13) |
| Banco de dados, com SQL ou com ORM | [app08](app08) e [app09](app09) |

## Projetos

### Fundamentos de HTTP, só com a biblioteca padrão

| Projeto | O que faz |
|---|---|
| [app01](app01) | Servidor HTTP que responde uma mensagem |
| [app02](app02) | Rotas e métodos HTTP |
| [app03](app03) | Leitura e resposta em JSON |
| [app04](app04) | API de produtos em memória, com categorias |
| [app05](app05) | CRUD de tarefas, com acesso concorrente protegido por mutex |
| [app06](app06) | Validação de cadastro e login, incluindo CPF |

### Organização e banco de dados

| Projeto | O que faz |
|---|---|
| [app07](app07) | API de livros separada em handlers, serviços e modelos |
| [app08](app08) | CRUD de notas com SQLite e `database/sql` |
| [app09](app09) | Produtos com GORM e SQLite |

### Segurança, arquivos e testes

| Projeto | O que faz |
|---|---|
| [app10](app10) | Autenticação JWT, renovação de token e perfis de acesso |
| [app11](app11) | Middlewares de log e de autenticação básica |
| [app12](app12) | Envio, download e exclusão de arquivos por uma página web |
| [app13](app13) | Calculadora HTTP com testes unitários e de integração |

### Arquitetura

| Projeto | O que faz |
|---|---|
| [app14](app14) | API de tarefas com configuração, camadas e encerramento controlado |
| [app15](app15) | Base de um blog em arquitetura hexagonal. Cadastro, login e perfil funcionam; as rotas de posts e comentários ainda não foram ligadas |

## Como rodar

Com Docker, sem instalar o Go:

```bash
docker compose up --build app10
```

O app responde em `http://localhost:8010`: a porta é 80 mais o número do projeto. Sem o nome, o comando sobe os 15.

Com Go 1.21 ou mais novo:

```bash
cd app10
go run .
```

Nesse caso, a porta é a 8080. Nos apps 14 e 15, use `go run ./cmd/server` e `go run ./cmd/api`. Os apps 08 e 09 usam SQLite e precisam de um compilador C, como o GCC.

Os apps 10 e 15 leem as chaves dos tokens das variáveis `JWT_SECRET` e, no app 10, `JWT_REFRESH_SECRET`. Sem elas, usam chaves temporárias.

## Testes

```bash
cd app10
go test ./...
```

A cada PR, o GitHub compila e testa os 15 projetos e confere se todos sobem no Docker.

## Licença

[MIT](LICENSE)
