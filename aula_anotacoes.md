# Solução do Desafio: Listagem de Ordens com Clean Architecture e Automação

Esta documentação detalha a implementação completa da solução do desafio de listagem de ordens exposta concorrentemente em REST, gRPC e GraphQL, incluindo automação total de infraestrutura e gerenciamento de condições de corrida (race conditions) na subida do ecossistema dockerizado.

---

## 1. Arquitetura da Solução

Seguimos fielmente os conceitos de desacoplamento do Clean Architecture para estruturar a listagem de ordens:

- **Entity Layer (Domain):** Adicionado o método `FindAll() ([]Order, error)` à interface `OrderRepository` em [order.go](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/src/internal/entity/order.go).
- **Database Layer (Infrastructure):** Implementado o método `FindAll()` na struct concreta do repositório em [order_repository.go](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/src/internal/infra/database/order_repository.go).
- **Use Case Layer:** Criado o caso de uso [list_orders.go](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/src/internal/usecase/list_orders.go) contendo a struct `ListOrdersUseCase`, DTOs de saída `ListOrdersOutputDTO` e a orquestração da consulta ao repositório.

---

## 2. Implementação das Portas de Entrada (Adapters)

### A. Web REST (HTTP)
- **Roteador Dinâmico:** Ajustamos a struct e construtor do `WebServer` chi em [webserver.go](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/src/internal/infra/web/webserver/webserver.go) para receber e mapear rotas parametrizadas por verbos HTTP específicos (`GET`, `POST`).
- **Handler de Listagem:** Injetamos a lógica de listagem adicionando o método `List(w, r)` ao `WebOrderHandler` em [order_handler.go](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/src/internal/infra/web/order_handler.go), respondendo em JSON na rota `GET /order`.

### B. gRPC (Protocol Buffers)
- **Protobuf Schema:** Atualizamos o [order.proto](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/src/internal/infra/grpc/proto/order.proto) com as mensagens `ListOrdersRequest` e `ListOrdersResponse` e o endpoint `ListOrders` no service `OrderService`.
- **Stub gRPC:** Incrementamos manualmente o arquivo de stubs [order.pb.go](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/src/internal/infra/grpc/pb/order.pb.go) para satisfazer as assinaturas gRPC sem depender de compiladores locais.
- **Service Adapter:** Implementamos a lógica do endpoint no [order_service.go](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/src/internal/infra/grpc/service/order_service.go).

### C. GraphQL (Queries)
- **Schema:** Adicionamos a query `listOrders: [Order!]!` ao [schema.graphqls](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/src/internal/infra/graph/schema.graphqls).
- **Geração de Resolver:** Executamos o gerador do gqlgen para reconstruir o schema e incluímos a chamada do use case no resolver do [schema.resolvers.go](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/src/internal/infra/graph/schema.resolvers.go).

---

## 3. Automação e Tratamento de Condições de Corrida

Para alcançar a automação total requerida pelo avaliador (`docker compose up` como comando único), implementamos duas estratégias no [main.go](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/src/cmd/orderSystem/main.go):

### A. Conexão Resiliente (Tratamento de Race Conditions)
Quando subimos o Docker Compose, o container do MySQL pode demorar alguns segundos para inicializar por completo e aceitar conexões locais, enquanto o container do Go sobe quase instantaneamente. 

Para evitar falhas de inicialização da aplicação, incluímos loops com retentativas na inicialização de banco e filas:
```go
for i := 0; i < 30; i++ {
    db, err = sql.Open(cfg.DBDriver, dataSourceName)
    if err == nil {
        err = db.Ping()
        if err == nil {
            break
        }
    }
    time.Sleep(2 * time.Second)
}
```
Isso dá uma janela de tolerância de até 60 segundos para os serviços subirem e estarem saudáveis.

### B. Migrações de Banco Automáticas no Bootstrap
Em vez de depender de migrações externas ou instaladores no Dockerfile, a própria aplicação Go se encarrega de rodar a migration assim que a conexão com o banco é estabelecida.

Usamos a biblioteca `golang-migrate` carregando os arquivos SQL declarados em `sql/migrations` (copiados para o container no [Dockerfile](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/src/Dockerfile)):
```go
m, err := migrate.New("file://sql/migrations", databaseURL)
err = m.Up()
```

---

## 4. Como Validar e Executar

1. **Subir o Ecossistema:** Execute o comando único na raiz do diretório do desafio (onde está o [docker-compose.yaml](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/docker-compose.yaml)):
   ```bash
   docker compose up --build
   ```
2. **Criar e Listar Ordens via REST:** Utilize o arquivo [api.http](file:///c:/Users/jorge/OneDrive/Documentos/PROJECTS/Pos_Go_Expert/04_Maio_2026/topics/5.Clean_Architecture/23_Desafio_Clean_Architecture/api.http) para fazer a requisição de criação (`POST :8000/order`) e listagem (`GET :8000/order`).
3. **Validar gRPC:** Conecte na porta `50051` via Evans:
   ```bash
   evans -r repl --port 50051
   call ListOrders
   ```
4. **Validar GraphQL:** Acesse `http://localhost:8080` e rode a Query:
   ```graphql
   query {
     listOrders {
       id
       price
       tax
       finalPrice
     }
   }
   ```
