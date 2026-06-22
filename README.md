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

### 1. REST API
Você pode testar diretamente utilizando o arquivo auxiliar [api.http](file:///C:/Users/jorge/OneDrive/Documentos/PROJECTS/goexpert-clean-arch-challenge/api.http) localizado na raiz do projeto (recomenda-se a extensão *REST Client* do VS Code):

#### Criar Pedido (POST):
```http
POST http://localhost:8000/order HTTP/1.1
Content-Type: application/json

{
    "id": "desafio-clean-arch",
    "price": 199.90,
    "tax": 19.99
}
```

#### Listar Pedidos (GET):
```http
GET http://localhost:8000/order HTTP/1.1
```

---

### 2. GraphQL (Playground na porta 8080)
Acesse no seu navegador a URL `http://localhost:8080/` para interagir com o Playground do GraphQL.

#### Query para Listar Pedidos:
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

#### Mutation para Criar Pedido:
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

---

### 3. gRPC (Porta 50051)
Para testar a comunicação gRPC de forma interativa, você pode utilizar o utilitário **Evans CLI**:

```bash
# Iniciar o cliente interativo usando reflection
evans -r repl --port 50051

# Dentro do terminal interativo do Evans, chame o serviço:
pb.OrderService@127.0.0.1:50051> call ListOrders
```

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
