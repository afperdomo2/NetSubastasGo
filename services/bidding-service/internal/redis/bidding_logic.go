package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// SetHighestBid guarda el precio actual si es mayor al que ya existe
func SetHighestBid(ctx context.Context, rdb *redis.Client, productID string, amount float64) (bool, error) {
	key := fmt.Sprintf("product:bid:%s", productID)

	// Definimos el script de Lua para ejecutar la lógica dentro de Redis
	// ARGV[1] es el nuevo monto de la puja
	script := `
		local currentBid = redis.call("GET", KEYS[1])
		if not currentBid or tonumber(ARGV[1]) > tonumber(currentBid) then
			redis.call("SET", KEYS[1], ARGV[1])
			return 1
		else
			return 0
		end
	`

	// Ejecutamos el script
	// KEYS[1] -> key ("product:bid:123")
	// ARGV[1] -> amount (150.50)
	result, err := rdb.Eval(ctx, script, []string{key}, amount).Int()
	if err != nil {
		return false, fmt.Errorf("[ERROR] ❌ Fallo al ejecutar script en Redis: %v", err)
	}

	// Si el script retorna 1, la puja fue aceptada
	return result == 1, nil
}
