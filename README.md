# NodeWatch

NodeWatch é um projeto de monitoramento de servidores
desenvolvido em Go, com foco em simplicidade, eficiência
e baixo consumo de recursos.

O objetivo é permitir que administradores acompanhem
o desempenho e a disponibilidade de seus servidores
através de uma plataforma centralizada.

## Status do projeto

Em desenvolvimento — v0.1.0

Atualmente, o NodeWatch Agent é capaz de coletar informações básicas do sistema operacional, incluindo hostname, arquitetura, quantidade de CPUs lógicas, versão do Go e identificador do processo (PID), além de pegar informações de utilizaão de CPU, memória ram e disco.

Atualmente o prgrama já está conseguindo gerar as metricas em formato JSON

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
Hostname: luciano
OS: linux
Architecture: amd64
CPUs: 4
Go Version: go1.26.4
PID: 177455
-------------------
CPU Information:
-------------------
Total de uso CPU: 4.81%
Uso por CPU:
  CPU 0: 4.00%
  CPU 1: 4.08%
  CPU 2: 5.05%
  CPU 3: 6.06%
-------------------
Memory Information:
-------------------
Total de memória: 14.86 GiB
Memória usada: 11.55 GiB
Memória disponível: 3.31 GiB
Percentual de memória usada: 77.71%
-------------------
Swap Memory Information:
-------------------
Total de swap: 4.00 GiB
Swap usada: 0.71 GiB
Swap livre: 3.29 GiB
Percentual de swap usada: 17.85%
-------------------
Disk Information:
-------------------
Dispositivo: /dev/nvme0n1p2
Ponto de montagem: /
Sistema de arquivos: ext4
Total de espaço: 232.64 GiB
Espaço usado: 72.48 GiB
Espaço livre: 148.27 GiB
Percentual de uso: 32.83%
-------------------
Dispositivo: /dev/nvme0n1p1
Ponto de montagem: /boot/efi
Sistema de arquivos: vfat
Total de espaço: 1.05 GiB
Espaço usado: 0.01 GiB
Espaço livre: 1.04 GiB
Percentual de uso: 0.59%
-------------------
Dispositivo: /dev/loop32
Ponto de montagem: /var/lib/waydroid/rootfs
Sistema de arquivos: ext4
Total de espaço: 232.64 GiB
Espaço usado: 72.48 GiB
Espaço livre: 148.27 GiB
Percentual de uso: 32.83%
-------------------
Dispositivo: /dev/loop33
Ponto de montagem: /var/lib/waydroid/rootfs/vendor
Sistema de arquivos: ext4
Total de espaço: 232.64 GiB
Espaço usado: 72.48 GiB
Espaço livre: 148.27 GiB
Percentual de uso: 32.83%
-------------------
```
```bash
go run ./cmd/agent --json
```
Saída esperada:

```json
{
  "timestamp": "2026-12-30T01:53:33.428369495Z",
  "agent_version": "0.1.0",
  "system": {
    "hostname": "luciano",
    "os": "linux",
    "architecture": "amd64",
    "cpus": 4,
    "go_version": "go1.26.4",
    "pid": 224111
  },
  "cpu": {
    "total_usage": 5.583756344547728,
    "per_cpu_usage": [
      2.0202020191627037,
      4.0404040411464095,
      2.040816328409452,
      5.00000000174623
    ]
  },
  "memory": {
    "total": 15956574208,
    "used": 10814124032,
    "available": 5142450176,
    "used_percent": 67.77221658630349
  },
  "swap": {
    "total": 4294963200,
    "used": 3630370816,
    "free": 664592384,
    "used_percent": 84.52623798965261
  },
  "disks": [
    {
      "device": "/dev/nvme0n1p2",
      "mountpoint": "/",
      "fs_type": "ext4",
      "total": 249792131072,
      "used": 78103351296,
      "free": 158925463552,
      "used_percent": 32.95099431100203
    },
    {
      "device": "/dev/nvme0n1p1",
      "mountpoint": "/boot/efi",
      "fs_type": "vfat",
      "total": 1124999168,
      "used": 6606848,
      "free": 1118392320,
      "used_percent": 0.5872758121008672
    },
    {
      "device": "/dev/loop32",
      "mountpoint": "/var/lib/waydroid/rootfs",
      "fs_type": "ext4",
      "total": 249792131072,
      "used": 78103351296,
      "free": 158925463552,
      "used_percent": 32.95099431100203
    },
    {
      "device": "/dev/loop33",
      "mountpoint": "/var/lib/waydroid/rootfs/vendor",
      "fs_type": "ext4",
      "total": 249792131072,
      "used": 78103351296,
      "free": 158925463552,
      "used_percent": 32.95099431100203
    }
  ]
}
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
|   ├── collector/
|   |   └── system.go
|   |   └── cpu.go
|   |   └── memory.go
|   |   └── disk.go
|   |   └── metrics.go
|   ├── units/
|   |   └── bytes.go
|   ├── display/
|   |   └── terminal.go
|   ├── serializer/
|   |   └── json.go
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
- [X] Monitoramento de disco
- [x] Serialização de métricas em JSON
- [ ] Comunicação entre Agent e Server
- [ ] Armazenamento em banco de dados
- [ ] Dashboard web
- [ ] Sistema de alertas