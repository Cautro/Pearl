package chat

import (
    "container/list"
    "context"
    "errors"
    "sync"
    "time"
)

const (
    DefaultChatAccessCacheTTL = 300 * time.Second
    maxChatAccessEntries      = 50_000
)

type ChatAccessLoader interface {
    LoadChatAccess(
        ctx context.Context,
        chatID, userID int64,
    ) (ChatAccess, error)
}

type chatAccessKey struct {
    ChatID int64
    UserID int64
}

type accessCacheEntry struct {
    key       chatAccessKey
    access    ChatAccess
    expiresAt time.Time
}

type accessCacheLoad struct {
    done        chan struct{}
    access      ChatAccess
    err         error
    invalidated bool
}

type ChatAccessCache struct {
    mu sync.Mutex

    loader ChatAccessLoader
    ttl    time.Duration

    entries map[chatAccessKey]*list.Element
    lru     *list.List

    loading map[chatAccessKey]*accessCacheLoad
}

func NewChatAccessCache(loader ChatAccessLoader, ttl time.Duration) (*ChatAccessCache, error) {
    if loader == nil {
        return nil, errors.New("chat: nil access loader")
    }

    if ttl <= 0 {
        return nil, errors.New("chat: invalid access cache TTL")
    }

    return &ChatAccessCache{
        loader:  loader,
        ttl:     ttl,
        entries: make(map[chatAccessKey]*list.Element),
        lru:     list.New(),
        loading: make(map[chatAccessKey]*accessCacheLoad),
    }, nil
}

func (c *ChatAccessCache) Get(ctx context.Context, chatID, userID int64) (ChatAccess, error) {
    if c == nil {
        return ChatAccess{}, errors.New("chat: nil access cache")
    }

    if err := ctx.Err(); err != nil {
        return ChatAccess{}, err
    }

    key := chatAccessKey{
        ChatID: chatID,
        UserID: userID,
    }

    for {
        c.mu.Lock()

        if element := c.entries[key]; element != nil {
            entry := element.Value.(*accessCacheEntry)

            if time.Now().Before(entry.expiresAt) {
                c.lru.MoveToFront(element)

                access := entry.access
                c.mu.Unlock()

                return access, nil
            }

            c.removeEntryLocked(element)
        }

        if call := c.loading[key]; call != nil {
            done := call.done
            c.mu.Unlock()

            select {
            case <-ctx.Done():
                return ChatAccess{}, ctx.Err()
            case <-done:
            }

            c.mu.Lock()

            if call.invalidated {
                c.mu.Unlock()
                continue
            }

            if call.err != nil {
                err := call.err
                c.mu.Unlock()
                return ChatAccess{}, err
            }

            if element := c.entries[key]; element != nil {
                entry := element.Value.(*accessCacheEntry)

                if time.Now().Before(entry.expiresAt) {
                    c.lru.MoveToFront(element)

                    access := entry.access
                    c.mu.Unlock()

                    return access, nil
                }

                c.removeEntryLocked(element)
            }

            c.mu.Unlock()
            continue
        }

        call := &accessCacheLoad{
            done: make(chan struct{}),
        }

        c.loading[key] = call
        c.mu.Unlock()

        access, err := c.loader.LoadChatAccess(
            ctx,
            chatID,
            userID,
        )

        c.mu.Lock()

        call.access = access
        call.err = err

        if err == nil && !call.invalidated {
            c.storeLocked(key, access)
        }

        delete(c.loading, key)
        close(call.done)

        invalidated := call.invalidated
        c.mu.Unlock()

        if invalidated {
            continue
        }

        return access, err
    }
}

func (c *ChatAccessCache) Invalidate(chatID, userID int64) {
    if c == nil {
        return
    }

    key := chatAccessKey{
        ChatID: chatID,
        UserID: userID,
    }

    c.mu.Lock()
    defer c.mu.Unlock()

    if element := c.entries[key]; element != nil {
        c.removeEntryLocked(element)
    }

    if call := c.loading[key]; call != nil {
        call.invalidated = true
    }
}

func (c *ChatAccessCache) InvalidateChat(chatID int64) {
    if c == nil {
        return
    }

    c.mu.Lock()
    defer c.mu.Unlock()

    for key, element := range c.entries {
        if key.ChatID == chatID {
            c.removeEntryLocked(element)
        }
    }

    for key, call := range c.loading {
        if key.ChatID == chatID {
            call.invalidated = true
        }
    }
}

func (c *ChatAccessCache) InvalidateUser(userID int64) {
    if c == nil {
        return
    }

    c.mu.Lock()
    defer c.mu.Unlock()

    for key, element := range c.entries {
        if key.UserID == userID {
            c.removeEntryLocked(element)
        }
    }

    for key, call := range c.loading {
        if key.UserID == userID {
            call.invalidated = true
        }
    }
}

func (c *ChatAccessCache) Clear() {
    if c == nil {
        return
    }

    c.mu.Lock()
    defer c.mu.Unlock()

    for _, call := range c.loading {
        call.invalidated = true
    }

    c.entries = make(map[chatAccessKey]*list.Element)
    c.lru.Init()
}

func (c *ChatAccessCache) storeLocked(key chatAccessKey, access ChatAccess) {
    entry := &accessCacheEntry{
        key:       key,
        access:    access,
        expiresAt: time.Now().Add(c.ttl),
    }

    if element := c.entries[key]; element != nil {
        element.Value = entry
        c.lru.MoveToFront(element)
        return
    }

    element := c.lru.PushFront(entry)
    c.entries[key] = element

    if len(c.entries) > maxChatAccessEntries {
        oldest := c.lru.Back()
        if oldest != nil {
            c.removeEntryLocked(oldest)
        }
    }
}

func (c *ChatAccessCache) removeEntryLocked(element *list.Element) {
    entry := element.Value.(*accessCacheEntry)

    delete(c.entries, entry.key)
    c.lru.Remove(element)
}