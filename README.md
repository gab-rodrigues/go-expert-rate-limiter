# Rate Limiter em Go

Um rate limiter configurável com suporte para limitação por IP e token de acesso.

## Funcionalidades

- **Middleware HTTP**: Funciona como middleware injetável em qualquer servidor web
- **Rate limiting por segundo**: Configuração precisa de requisições por segundo
- **Limitação por IP e Token**: Suporte duplo com prioridade para tokens
- **Tempo de bloqueio configurável**: Controle personalizado do tempo de bloqueio
- **Configuração via Viper**: Suporte a YAML, JSON, TOML e variáveis de ambiente
- **Hierarquia de configuração**: Env vars > arquivo config > defaults
- **Strategy Pattern**: Interface para trocar mecanismos de persistência facilmente
- **Redis com Docker Compose**: Configuração pronta para produção
- **Lógica separada**: Rate limiter desacoplado do middleware
- **Validação automática**: Configuração validada na inicialização

## Requisitos

- **Docker** (20.10+)
- **Docker Compose** (v2.0+)

## Como usar

### 1. Executar a aplicação
```bash
docker compose up -d --build
```

### 2. Executar os testes
```bash
# Roda todos os testes unitários
docker compose --profile testing up --build test

# Ver logs dos testes
docker compose --profile testing logs test
```

### 3. Comandos úteis
```bash
# Parar todos os serviços
docker compose down

# Ver logs da aplicação
docker compose logs -f app

# Rebuild sem cache
docker compose build --no-cache

# Limpar volumes (reset Redis data)
docker compose down -v
```

### 4. Testar a aplicação

Usar o arquivo httpCommands.http para testar pelo IP ou token

## Configuração

### Hierarquia de Configuração (Viper)

1. **Variáveis de ambiente** (prioridade máxima)
2. **Arquivo de configuração** (config.yaml, config.json, config.toml)
3. **Valores padrão** (fallback)

### Arquivo config.yaml (recomendado)

```yaml
# Server Configuration
server:
  port: 8080

# Redis Configuration
redis:
  addr: "localhost:6379"
  password: ""
  db: 0

# IP Rate Limiting Configuration
ip_rate_limit:
  requests_per_second: 10
  block_duration_seconds: 60

# Token Rate Limiting Configuration
token_configs:
  abc123:
    requests_per_second: 100
    block_duration_seconds: 30
    description: "Premium Token"
  
  def456:
    requests_per_second: 1000
    block_duration_seconds: 10
    description: "Medium Token"
    
  xyz789:
    requests_per_second: 1
    block_duration_seconds: 120
    description: "Basic Token"

# Development/Debug Settings
debug:
  enabled: false
  log_level: "info"
```

### Variáveis de Ambiente

Use o prefixo `RATE_LIMITER_` e substitua pontos por underscores:

```bash
# Exemplos:
RATE_LIMITER_SERVER_PORT=8080
RATE_LIMITER_REDIS_ADDR=localhost:6379
RATE_LIMITER_IP_RATE_LIMIT_REQUESTS_PER_SECOND=10
RATE_LIMITER_TOKEN_CONFIGS_ABC123_REQUESTS_PER_SECOND=100
```

## Arquitetura

### Strategy Pattern para Persistência

O rate limiter implementa o padrão Strategy através da interface `Storage`:

```go
type Storage interface {
    Increment(ctx context.Context, key string, window time.Duration) (int64, error)
    Close() error
}
```

Implementações disponíveis:
- `RedisStorage`: Implementação padrão usando Redis

## Comportamento

1. **Rate Limiting**:
   - Por segundo (não por minuto)
   - Token válido: usa configuração específica do token
   - Token inválido/ausente: usa configuração de IP
   - Bloqueio configurável quando limite excedido

2. **Resposta HTTP 429**:
   ```json
   {
     "error": "you have reached the maximum number of requests or actions allowed within a certain time frame"
   }
   ```

3. **Headers de Token**:
   ```bash
   curl -H "API_KEY: abc123" http://localhost:8080/
   ```

## Testes

## Testes Automatizados

O projeto possui uma suíte completa de testes unitários que cobrem todos os componentes críticos:

### Executar Testes

**Com Docker Compose (Recomendado):**
```bash
# Todos os testes
docker compose --profile testing up --build test

# Ver logs detalhados
docker compose --profile testing logs test

# Rodar novamente (sem rebuild)
docker compose --profile testing up test

# Testes com benchmarks 
docker compose --profile testing up --build benchmark
```

**Localmente (opcional):**
```bash
# Todos os testes
go test -v

# Com benchmarks
go test -bench=. -benchmem

# Com coverage
go test -cover
```

## Dependências

- `github.com/go-redis/redis/v8`: Cliente Redis
- `github.com/spf13/viper`: Configuração avançada (YAML, JSON, TOML, env vars)

## Requisitos Atendidos

- Middleware injetável
- Configuração por segundo
- Tempo de bloqueio configurável
- Configuração via variáveis de ambiente/.env
- Limitação por IP e token
- Resposta HTTP 429 padronizada
- Armazenamento Redis
- Strategy pattern para persistência
- Lógica separada do middleware
- Docker Compose para Redis