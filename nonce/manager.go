package nonce

import (
    "sync"
)

// StoreReader: Interface agar Nonce tidak tergantung pada BVMStore
type StoreReader interface {
    Get(key string, target interface{}) error
    Put(key string, value interface{}) error
}

type NonceManager struct {
    store StoreReader
    mu    sync.RWMutex
    cache map[string]uint64
}

func NewNonceManager(store StoreReader) *NonceManager {
    return &NonceManager{
        store: store,
        cache: make(map[string]uint64),
    }
}

func (m *NonceManager) GetNextNonce(address string) uint64 {
    m.mu.RLock()
    defer m.mu.RUnlock()

    if n, ok := m.cache[address]; ok {
        return n
    }

    var n uint64
    // Prefix "n:" tetap kita jaga agar konsisten dengan standar Jenderal
    err := m.store.Get("n:"+address, &n)
    if err != nil {
        return 0
    }
    return n
}

func (m *NonceManager) Increment(address string) error {
    m.mu.Lock()
    defer m.mu.Unlock()

    current := m.GetNextNonce(address)
    newNonce := current + 1

    m.cache[address] = newNonce
    return m.store.Put("n:"+address, newNonce)
}

func (m *NonceManager) SetNonce(address string, newNonce uint64) error {
    m.mu.Lock()
    defer m.mu.Unlock()

    m.cache[address] = newNonce
    return m.store.Put("n:"+address, newNonce)
}
