package storage

import (
	"hash/fnv"
	"log/slog"
)

const CountShards = 4

type ShardedStorage[K comparable, V any] struct {
	shards [CountShards]*IndexedStorage[K, V]
}

func NewShardedStorage[K comparable, V any](capacity int) *ShardedStorage[K, V] {
	store := &ShardedStorage[K, V]{}

	// Распределяем начальную ёмкость между шардами
	shardCapacity := (capacity + CountShards - 1) / CountShards

	// Инициализируем каждое хранилище отдельно
	for i := 0; i < CountShards; i++ {
		store.shards[i] = NewIndexedStorage[K, V](shardCapacity)
	}

	return store
}

func (store *ShardedStorage[K, V]) getShard(symbol string) *IndexedStorage[K, V] {
	h := fnv.New32a()                // Создаём хеш-функцию
	h.Write([]byte(symbol))          // Передаём торговую пару для вычисления хеша
	index := h.Sum32() % CountShards // Определяем индекс шарда
	return store.shards[index]       // Возвращаем нужное хранилище
}

// Добавляет элемент в соответствующий шард.
func (store *ShardedStorage[K, V]) Put(symbol string, key K, value V) {
	shard := store.getShard(symbol)
	shard.Put(key, value)
}

// Получает элемент из соответствующего шарда.
func (store *ShardedStorage[K, V]) Get(symbol string, key K) (V, bool) {
	shard := store.getShard(symbol)
	return shard.GetOrder(key)
}

// Обновляет элемент внутри соответствующего шарда.
func (store *ShardedStorage[K, V]) Update(symbol string, key K, modif func(V) V, logger *slog.Logger) (V, bool) {
	shard := store.getShard(symbol)
	return shard.Update(key, modif)
}
