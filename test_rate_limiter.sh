#!/bin/bash

echo "=== Testando Rate Limiter ==="
echo "Certifique-se de que o server está rodando em localhost:8080"
echo "E que o Redis está rodando em localhost:6379"
echo ""

# Função para fazer requisições e mostrar resultado
test_requests() {
    local name="$1"
    local header="$2"
    local count="$3"
    local delay="$4"
    
    echo "--- Testando: $name ---"
    
    for i in $(seq 1 $count); do
        if [ -n "$header" ]; then
            response=$(curl -s -w "%{http_code}" -H "$header" http://localhost:8080/)
        else
            response=$(curl -s -w "%{http_code}" http://localhost:8080/)
        fi
        
        http_code="${response: -3}"
        body="${response%???}"
        
        if [ "$http_code" = "200" ]; then
            echo "✅ Request $i: Success - $body"
        elif [ "$http_code" = "429" ]; then
            echo "❌ Request $i: Rate Limited (429) - $(echo "$body" | jq -r '.error' 2>/dev/null || echo "Rate limit exceeded")"
        else
            echo "⚠️  Request $i: HTTP $http_code"
        fi
        
        sleep $delay
    done
    echo ""
}

# Teste 1: Sem token (limite por IP: 10 req/s, bloqueio 60s)
echo "🧪 Teste 1: Requisições sem token (limite IP: 10 req/s, bloqueio 60s)"
test_requests "Sem Token" "" 12 0.5

# Aguardar um pouco antes do próximo teste
echo "⏰ Aguardando 5 segundos antes do próximo teste..."
sleep 5

# Teste 2: Com token premium (abc123: 100 req/s, bloqueio 30s)
echo "🧪 Teste 2: Token premium abc123 (100 req/s, bloqueio 30s)"
test_requests "Token Premium" "API_KEY: abc123" 15 0.2

# Teste 3: Com token inválido (volta para limite de IP)
echo "🧪 Teste 3: Token inválido (volta para limite IP)"
test_requests "Token Inválido" "API_KEY: invalid-token" 12 0.5

# Teste 4: Token básico (xyz789: 50 req/s, bloqueio 120s)
echo "🧪 Teste 4: Token básico xyz789 (50 req/s, bloqueio 120s)"
test_requests "Token Básico" "API_KEY: xyz789" 10 0.3

# Teste 5: Teste rápido para exceder limite
echo "🧪 Teste 5: Exceder limite rapidamente (sem token)"
test_requests "Burst Test" "" 15 0.1

echo "=== Testes Concluídos ==="
echo ""
echo "📊 Para monitorar o Redis:"
echo "docker-compose exec redis redis-cli"
echo "Redis> KEYS *"
echo "Redis> TTL ip:127.0.0.1"
echo "Redis> GET token:abc123"
echo ""
echo "🔧 Configurações atuais (config.env):"
echo "- IP: 10 req/s, bloqueio 60s"
echo "- Token abc123: 100 req/s, bloqueio 30s"
echo "- Token def456: 1000 req/s, bloqueio 10s"
echo "- Token xyz789: 50 req/s, bloqueio 120s"
