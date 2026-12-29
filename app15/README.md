# App15 - Blog API com Arquitetura Hexagonal

## Descrição
Este projeto implementa uma API completa para um sistema de blog, utilizando arquitetura hexagonal (também conhecida como arquitetura de portas e adaptadores) para garantir uma separação clara de responsabilidades e facilitar a manutenção e testabilidade do código.

## O que funciona hoje
- Cadastro, login e perfil do usuário, com tokens JWT
- Usuários guardados em memória, por trás de uma interface que permite trocar o banco
- Entidades e serviços de posts e comentários, com as regras de negócio

As rotas de posts e comentários ainda não foram ligadas à API.

## Arquitetura do Projeto

O projeto segue a arquitetura hexagonal (também conhecida como ports and adapters):

```
app15/
│
├── cmd/                     # Pontos de entrada da aplicação
│   └── api/                 # API HTTP
│       └── main.go          # Ponto de entrada principal
│
├── internal/                # Código interno não reutilizável
│   ├── domain/              # Entidades e regras de negócio
│   │   ├── user.go          # Entidade de usuário
│   │   ├── post.go          # Entidade de post
│   │   └── comment.go       # Entidade de comentário
│   │
│   ├── application/         # Casos de uso/serviços da aplicação
│   │   ├── auth_service.go  # Serviço de autenticação
│   │   ├── post_service.go  # Serviço de posts
│   │   └── comment_service.go # Serviço de comentários
│   │
│   ├── ports/               # Portas (interfaces) para adaptadores
│   │   ├── repositories/    # Interfaces para repositórios
│   │   └── services/        # Interfaces para serviços
│   │
│   └── adapters/            # Adaptadores para infraestrutura externa
│       ├── http/            # Adaptadores para API HTTP
│       │   ├── handlers/    # Handlers HTTP
│       │   ├── middleware/  # Middleware HTTP
│       │   └── router.go    # Configuração de rotas
│       └── db/              # Adaptadores para banco de dados
│           └── memory/      # Implementação em memória
```

## Como Executar
1. Certifique-se de ter Go instalado (versão 1.20+)
2. Clone este repositório
3. Defina as variáveis de ambiente listadas no `.env.example`. O arquivo `.env` não é lido automaticamente
4. Execute o comando:
   ```
   go run cmd/api/main.go
   ```
5. A API estará disponível em http://localhost:8080

## Rotas da API

### Autenticação
- `POST /api/auth/register` - Registro de novo usuário
- `POST /api/auth/login` - Login de usuário
- `GET /api/auth/profile` - Dados do usuário autenticado
- `GET /health` - Situação do servidor

## Conceitos Abordados
- **Arquitetura Hexagonal**: Separação clara entre domínio, aplicação e infraestrutura
- **SOLID**: Aplicação dos princípios SOLID
- **Injeção de Dependência**: Desacoplamento através de interfaces
- **Clean Code**: Práticas de código limpo e manutenível
- **RESTful API**: Design de API seguindo princípios REST
- **Autenticação e Autorização**: Implementação de sistema de autenticação com JWT
- **Middleware**: Uso de middleware para aspectos transversais como logging e autenticação

## Observações
- Este projeto foi criado para fins didáticos e demonstra boas práticas de desenvolvimento
- Em um ambiente de produção, seria necessário adicionar mais recursos como:
  - Persistência em banco de dados relacional ou NoSQL
  - Cache para melhorar desempenho
  - Métricas e monitoramento
  - CI/CD para implantação automatizada 