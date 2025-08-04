# First Go API

🚀 **API REST simples desenvolvida em Go para aprendizado**

Uma API de blog básica construída como projeto de estudo da linguagem Go, implementando autenticação JWT e operações CRUD.

## 📋 Funcionalidades

- **Autenticação**: Login com JWT
- **Usuários**: Registro e listagem de usuários
- **Blog**: Criação de posts
- **Health Check**: Endpoint de monitoramento

## 🛠️ Tecnologias

- **Go 1.24.4**
- **PostgreSQL** (banco de dados)
- **SQLC** (geração de código SQL type-safe)
- **JWT** (autenticação)
- **bcrypt** (hash de senhas)

## 📁 Estrutura do Projeto

```
├── main.go              # Entrada da aplicação
├── internal/
│   ├── handlers/        # Manipuladores HTTP
│   ├── routes/          # Definição de rotas
│   ├── store/           # Acesso ao banco (gerado pelo SQLC)
│   ├── migrations/      # Esquema e queries SQL
│   └── utils/           # Utilitários (JWT, passwords)
├── models/              # Estruturas de dados
├── dtos/                # Request/Response objects
├── dbconfig/            # Configuração do banco
└── serverconfig/        # Configuração do servidor
```

## 🚀 Como executar

1. **Clone o repositório**

   ```bash
   git clone https://github.com/seu-usuario/first-go-api.git
   cd first-go-api
   ```

2. **Configure o banco PostgreSQL**

   ```bash
   # Crie um banco chamado 'restapi'
   # Ajuste as credenciais no .env
   ```

3. **Configure as variáveis de ambiente**

   ```bash
   cp .env.example .env
   # Edite o .env com suas configurações
   ```

4. **Execute as migrações**

   ```bash
   # Aplique o schema do banco (schema.sql)
   ```

5. **Execute a aplicação**
   ```bash
   go run main.go
   ```

A API estará rodando em `http://localhost:8080`

## 📡 Endpoints

### Health

- `GET /health` - Status da API

### Autenticação

- `POST /auth/login` - Login do usuário

### Usuários

- `POST /user/register` - Registro de usuário
- `GET /user/users` - Listar usuários

### Blog

- `POST /blog/post` - Criar post

## 📝 Exemplo de uso

```bash
# Registrar usuário
curl -X POST http://localhost:8080/user/register \
  -H "Content-Type: application/json" \
  -d '{"username":"user","email":"user@email.com","password":"123456"}'

# Login
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"user","password":"123456"}'
```

## 🎯 Objetivo de Aprendizado

Este projeto foi desenvolvido para:

- Aprender sintaxe e conceitos do Go
- Implementar uma API REST completa
- Trabalhar com banco de dados PostgreSQL
- Usar ferramentas como SQLC para geração de código
- Implementar autenticação JWT
- Estruturar um projeto Go seguindo boas práticas

---

⭐ **Projeto de estudo** - Desenvolvido durante o aprendizado de Go
