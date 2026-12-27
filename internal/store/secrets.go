package store

// AIKey is the name of the AI's key in its file.
const AIKey = "key"

// AIKey reads the key of the AI the owner set up.
func (s *Store) AIKey() (string, error) { return s.aiKeys.Get(AIKey) }

// SetAIKey replaces the key of the AI; "" removes it.
func (s *Store) SetAIKey(key string) error { return s.aiKeys.Set(AIKey, key) }

// LinkSecret reads a secret of something the owner linked, by its name: a token, a password, an address.
func (s *Store) LinkSecret(name string) (string, error) { return s.tokens.Get(name) }

// SetLinkSecret replaces such a secret; "" removes it.
func (s *Store) SetLinkSecret(name, secret string) error { return s.tokens.Set(name, secret) }
