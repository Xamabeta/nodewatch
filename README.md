# NodeWatch

NodeWatch é um projeto de monitoramento de servidores
desenvolvido em Go, com foco em simplicidade, eficiência
e baixo consumo de recursos.

O objetivo é permitir que administradores acompanhem
o desempenho e a disponibilidade de seus servidores
através de uma plataforma centralizada.

## Status do projeto

Em desenvolvimento — v0.1.0

Atualmente, o NodeWatch Agent é capaz de coletar informações básicas do sistema operacional, incluindo hostname, arquitetura, quantidade de CPUs lógicas, versão do Go e identificador do processo (PID).

## Arquitetura

O projeto será dividido em dois componentes principais:

- **Agent:** responsável por coletar métricas do sistema
  operacional e enviá-las ao servidor central.

- **Server:** responsável por receber, armazenar e
  disponibilizar as métricas coletadas pelos agentes.

## Tecnologias

### Em utilização

- Go
- Git

### Planejadas

- PostgreSQL
- Docker
- HTMX
- Tailwind CSS

## Pré-requisitos

- Go 1.26.4 ou superior

Para verificar a versão instalada:

```bash
go version
```

## Como executar

Execute os comandos abaixo na raiz do projeto.

### Agent

```bash
go run ./cmd/agent
```

Saída esperada:

```text
NodeWatch Agent v0.1.0
System Information:
-------------------
Hostname: Hostname
OS: linux
Architecture: amd64
CPUs: 4
Go Version: go1.26.4
PID: 105781
```

### Server

```bash
go run ./cmd/server
```

Saída esperada:

```text
NodeWatch Server v0.1.0
```

## Como compilar

### Agent

```bash
go build -o bin/agent ./cmd/agent
```

### Server

```bash
go build -o bin/server ./cmd/server
```

Os executáveis serão gerados no diretório `bin`.

## Validação

Para verificar a compilação e executar as análises
do projeto:

```bash
go build ./...
go vet ./...
go test ./...
```

## Estrutura do projeto

```text
nodewatch/
├── cmd/
│   ├── agent/
│   │   └── main.go
│   └── server/
│       └── main.go
├── internal/
|   └── collector/
|      └── system.go
│   └── version/
│       └── version.go
├── .gitignore
├── AGENTS.md
├── go.mod
└── README.md
```

## Roadmap

- [x] Estrutura inicial do projeto
- [x] Versionamento compartilhado
- [x] Coleta de informações do sistema operacional
- [ ] Monitoramento de CPU
- [ ] Monitoramento de memória RAM
- [ ] Monitoramento de disco
- [ ] Serialização de métricas em JSON
- [ ] Comunicação entre Agent e Server
- [ ] Armazenamento em banco de dados
- [ ] Dashboard web
- [ ] Sistema de alertas