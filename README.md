# Desafio: Clean Architecture - Listagem de Orders

Este repositório contém a implementação do desafio de **Clean Architecture** do curso Go Expert. O objetivo é demonstrar o desacoplamento de camadas através da implementação de um caso de uso único (`ListOrdersUseCase`) exposto simultaneamente por três interfaces de comunicação diferentes: **REST**, **gRPC** e **GraphQL**.

---

## 🎯 Tecnologias e Padrões Utilizados

- **Linguagem:** Go 1.24
- **Arquitetura:** Clean Architecture (Desacoplamento de domínio, casos de uso e infraestrutura)
- **Gerenciamento de Dependências:** Google Wire (Injeção automática de dependências)
- **Comunicação:**
  - **REST:** Utilizando Go-Chi
  - **gRPC:** Protobuf v3 + gRPC-Go
  - **GraphQL:** Gqlgen
- **Mensageria:** RabbitMQ (Publicação de eventos ao criar pedidos)
- **Banco de Dados:** MySQL 8.0 + Migrações automáticas com `golang-migrate`
- **Orquestração:** Docker & Docker Compose

---

## 🚀 Como Executar o Projeto

Para executar o projeto de forma totalmente automatizada (banco de dados, RabbitMQ, migrações e servidores REST, gRPC e GraphQL), basta rodar o comando único abaixo na raiz do repositório:

```bash
docker compose up --build
```

### 🐳 Resiliência na Inicialização (Race Conditions)
A aplicação foi projetada para evitar falhas de inicialização comuns quando o banco de dados ou o RabbitMQ ainda estão subindo. O entrypoint em Go implementa um mecanismo de **retentativa robusto** (30 tentativas com intervalos de 2 segundos) que realiza o `Ping()` no banco de dados e tenta abrir o canal de mensageria antes de disparar as migrações e expor os servidores de comunicação.

---

## 📡 Portas e Serviços Disponibilizados

| Serviço | Porta | Descrição / Endpoints |
| :--- | :--- | :--- |
| **REST API** | `8000` | Endpoints HTTP: `POST /order` (Criar) e `GET /order` (Listar) |
| **gRPC Server** | `50051` | Porta de comunicação RPC (métodos `CreateOrder` e `ListOrders`) |
| **GraphQL API** | `8080` | Playground interativo disponível em `http://localhost:8080/` |

---

## 🛠️ Como Testar os Serviços

### 1. REST API (Porta `8000`)

Você pode testar utilizando o arquivo auxiliar [api.http](file:///C:/Users/jorge/OneDrive/Documentos/PROJECTS/goexpert-clean-arch-challenge/api.http) na raiz do projeto (recomendado no VS Code com a extensão *REST Client*) ou via terminal:

#### 🐧 Linux & 🍎 macOS (Terminal / Bash)
* **Criar Pedido (POST):**
  ```bash
  curl -X POST -H "Content-Type: application/json" -d '{"id": "desafio-clean-arch", "price": 199.90, "tax": 19.99}' http://localhost:8000/order
  ```
* **Listar Pedidos (GET):**
  ```bash
  curl -s http://localhost:8000/order
  ```

#### 🪟 Windows (PowerShell)
* **Criar Pedido (POST):**
  ```powershell
  Invoke-RestMethod -Uri "http://localhost:8000/order" -Method Post -Body '{"id": "desafio-clean-arch", "price": 199.90, "tax": 19.99}' -ContentType "application/json" | ConvertTo-Json
  ```
* **Listar Pedidos (GET):**
  ```powershell
  Invoke-RestMethod -Uri "http://localhost:8000/order" -Method Get | ConvertTo-Json
  ```

---

### 2. GraphQL API (Porta `8080` - Teste via Browser)

Esta é a forma recomendada e mais simples de testar o GraphQL.

1. **Acesse no seu navegador:** [http://localhost:8080/](http://localhost:8080/) para abrir o Playground interativo.
2. **Execute a Query para Listar Pedidos:**
   ```graphql
   query ListAllOrders {
     listOrders {
       id
       price
       tax
       finalPrice
     }
   }
   ```
3. **Execute a Mutation para Criar Pedido:**
   ```graphql
   mutation CreateNewOrder {
     createOrder(input: {
       id: "order-graphql-1"
       price: 350.00
       tax: 35.00
     }) {
       id
       price
       tax
       finalPrice
     }
   }
   ```

*Nota: Se preferir testar via linha de comando:*
* **Linux/macOS (curl):** `curl -s -X POST -H "Content-Type: application/json" -d '{"query": "query { listOrders { id price tax finalPrice } }"}' http://localhost:8080/query`
* **Windows (PowerShell):** `Invoke-RestMethod -Uri "http://localhost:8080/query" -Method Post -Body '{"query": "query { listOrders { id price tax finalPrice } }"}' -ContentType "application/json" | ConvertTo-Json`

---

### 3. gRPC Server (Porta `50051` - Teste via Evans CLI)

Esta é a forma interativa recomendada para testar o servidor gRPC (utilizando o **Evans CLI** instalado localmente):

1. **Iniciar o cliente interativo usando reflection:**
   ```bash
   evans -r repl --port 50051
   ```
2. **Dentro do terminal interativo do Evans, chame o método de listagem:**
   ```bash
   pb.OrderService@127.0.0.1:50051> call ListOrders
   ```
3. **Ou para criar um novo pedido via gRPC:**
   ```bash
   pb.OrderService@127.0.0.1:50051> call CreateOrder
   ```

*Nota: Se preferir testar via linha de comando direta (grpcurl):*
* `grpcurl -plaintext localhost:50051 pb.OrderService/ListOrders`

---

## 📁 Estrutura de Pastas do Projeto

```text
├── api.http                # Arquivo com requisições REST
├── docker-compose.yaml     # Orquestrador local da infraestrutura
├── README.md               # Este guia do projeto
└── src
    ├── Dockerfile          # Multi-stage build para Go
    ├── cmd/orderSystem     # Entrypoint da aplicação (main.go e wire.go)
    ├── configs             # Configuração da aplicação (Viper)
    ├── internal
    │   ├── entity          # Entidades de Domínio e interfaces dos Repositórios
    │   ├── usecase         # Casos de Uso (CreateOrder e ListOrders)
    │   └── infra           # Implementações (Database, Web, gRPC, GraphQL)
    ├── pkg                 # Pacotes utilitários genéricos (Event Dispatcher)
    └── sql/migrations      # Migrações DDL da tabela orders
```
