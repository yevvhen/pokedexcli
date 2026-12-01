package pokecache

type Cache struct {
	data map[string][]byte
}

func NewCache() *Cache {
	data := map[string][]byte{}
	return &Cache{
		data: data,
	}
}

func (c *Cache) Add(key string, val []byte) {
	owned := make([]byte, len(val))
	copy(owned, val)
	c.data[key] = owned
}

func (c *Cache) Get(key string) ([]byte, bool) {
	value, ok := c.data[key]
	return value, ok
}
