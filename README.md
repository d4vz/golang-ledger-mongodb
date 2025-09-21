# Golang Ledger MongoDB

Um projeto de teste para implementar um sistema de ledger financeiro usando Go, MongoDB e Redis.

## Visão Geral

Este projeto demonstra a implementação de um ledger financeiro com controle de concorrência otimista, garantindo consistência de dados em cenários de alta concorrência. O sistema permite criar ledgers e processar transações de forma segura e auditável.

## Características

- **Controle de Concorrência Otimista**: Usa sequence numbers para evitar conflitos
- **Idempotência**: Transações duplicadas são detectadas e rejeitadas
- **Lock Distribuído**: Redis para controle de concorrência entre instâncias
- **Retry Logic**: Tentativas automáticas em caso de conflitos de sequence
- **Cobertura de Testes**: 58.7% de cobertura no pacote principal
- **Mocks Automatizados**: Usando Mockery para testes unitários

## Tecnologias

- **Go 1.24.4**
- **MongoDB** - Armazenamento principal
- **Redis** - Cache e locks distribuídos
- **Gin** - Framework HTTP
- **Testify** - Framework de testes
- **Mockery** - Geração de mocks

## Estrutura do Projeto

```
├── cmd/
│   └── main.go                 # Ponto de entrada da aplicação
├── internal/
│   ├── config/                 # Configurações
│   ├── ledger/                 # Domínio do ledger
│   ├── transactions/           # Domínio das transações
│   ├── platform/               # Integrações (MongoDB, Redis)
│   ├── router/                 # Rotas HTTP
│   └── mocks/                  # Mocks gerados automaticamente
├── coverage/                   # Relatórios de cobertura
├── .mockery.yaml              # Configuração do Mockery
├── docker-compose.yml         # MongoDB e Redis
└── Makefile                   # Comandos de build e teste
```

## Instalação

### Pré-requisitos

- Go 1.24.4+
- Docker e Docker Compose
- Make

### Configuração

1. Clone o repositório:

```bash
git clone https://github.com/d4vz/golang-ledger-mongodb.git
cd golang-ledger-mongodb
```

2. Instale as dependências:

```bash
go mod download
```

3. Suba os serviços de infraestrutura:

```bash
docker-compose up -d
```

## Uso

### Executar a aplicação

```bash
make run
```

### Executar testes

```bash
make test
```

### Gerar relatório de cobertura

```bash
make test-coverage          # Resumo no terminal
make coverage-html          # Relatório HTML detalhado
```

### Limpar arquivos de cobertura

```bash
make coverage-clean
```

## API Endpoints

### Criar Ledger

```http
POST /ledgers
Content-Type: application/json

{
  "currency": "USD",
  "initial_balance": 1000
}
```

### Processar Transação

```http
POST /transactions
Content-Type: application/json

{
  "ledger_id": "507f1f77bcf86cd799439011",
  "amount": -100,
  "currency": "USD"
}
```

## Conceitos Implementados

### Optimistic Locking

O sistema usa controle de concorrência otimista baseado em sequence numbers. Cada ledger mantém um `last_sequence` que é incrementado a cada transação. Isso evita conflitos sem usar locks pesados.

### Idempotência

Transações são identificadas por uma chave de idempotência gerada a partir dos dados da transação, prevenindo processamento duplicado.

### Retry com Backoff

Em caso de conflitos de sequence, o sistema automaticamente tenta novamente com um número limitado de tentativas.

## Testes

O projeto inclui testes unitários abrangentes com:

- **Handler Tests**: Testes de endpoints HTTP
- **Service Tests**: Lógica de negócio
- **Mocks**: Interfaces mockadas para isolamento

### Executar testes específicos

```bash
go test ./internal/transactions -v
```

### Cobertura atual

- **Transactions**: 58.7%
- **Total**: 17.2%

## Desenvolvimento

### Gerar novos mocks

```bash
mockery
```

### Estrutura de testes

Os testes estão organizados em pacotes `*_test` para evitar ciclos de importação e usar mocks adequadamente.

## Melhorias Futuras

- [ ] Implementar testes de integração com testcontainers
- [ ] Adicionar métricas e observabilidade
- [ ] Implementar sharding para alta escala
- [ ] Adicionar autenticação e autorização
- [ ] Event sourcing para auditoria completa
- [ ] API GraphQL

## Contribuição

Este é um projeto de teste e aprendizado. Sinta-se à vontade para explorar, fazer fork e experimentar com diferentes abordagens.

## Licença

MIT License - veja o arquivo LICENSE para detalhes.
