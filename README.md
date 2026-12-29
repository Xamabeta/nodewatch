# NodeWatch

NodeWatch é um projeto de monitoramento de servidores
desenvolvido em Go, com foco em simplicidade, eficiência
e baixo consumo de recursos.

O objetivo é permitir que administradores acompanhem
o desempenho e a disponibilidade de seus servidores
através de uma plataforma centralizada.

## Status do projeto

Em desenvolvimento — v0.1.0

Atualmente, o NodeWatch Agent é capaz de coletar informações básicas do sistema operacional, incluindo hostname, arquitetura, quantidade de CPUs lógicas, versão do Go e identificador do processo (PID), além de pegar informações de CPU e memória.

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
- gopsutil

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
-------------------
System Information:
-------------------
Hostname: luciano
OS: linux
Architecture: amd64
CPUs: 4
Go Version: go1.26.4
PID: 154301
-------------------
CPU Information:
-------------------
Total de uso CPU: 7.91%
Uso por CPU:
  CPU 0: 7.07%
  CPU 1: 12.12%
  CPU 2: 3.06%
  CPU 3: 3.03%
-------------------
Memory Information:
-------------------
Total de memória: 14.86 GiB
Memória usada: 9.69 GiB
Memória disponível: 5.17 GiB
Percentual de memória usada: 65.21%
-------------------
Swap Memory Information:
-------------------
Total de swap: 4.00 GiB
Swap usada: 0.12 GiB
Swap livre: 3.88 GiB
Percentual de swap usada: 2.99%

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
|       └── system.go
|       └── cpu.go
|       └── memory.go
│   └── version/
│       └── version.go
├── .gitignore
├── AGENTS.md
├── go.mod
├── go.sum
└── README.md
```

## Roadmap

- [x] Estrutura inicial do projeto
- [x] Versionamento compartilhado
- [x] Coleta de informações do sistema operacional
- [x] Monitoramento de CPU
- [x] Monitoramento de memória RAM
- [ ] Monitoramento de disco
- [ ] Serialização de métricas em JSON
- [ ] Comunicação entre Agent e Server
- [ ] Armazenamento em banco de dados
- [ ] Dashboard web
- [ ] Sistema de alertas