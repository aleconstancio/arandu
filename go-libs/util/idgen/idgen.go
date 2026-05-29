package idgen

import "github.com/google/uuid"

func NewID() string { return uuid.New().String() }

func NewPrefixedID(prefix string) string { return prefix + "_" + uuid.New().String()[:12] }
