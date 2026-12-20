package hw10programoptimization

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

type User struct {
	ID       int
	Name     string
	Username string
	Email    string
	Phone    string
	Password string
	Address  string
}

type DomainStat map[string]int

// GetDomainStat считает адреса электронной почты по доменам в указанной зоне.
// Например, для зоны ru адреса на mail.ru и yandex.ru учитываются отдельно.
func GetDomainStat(r io.Reader, domain string) (DomainStat, error) {
	suffix := "." + domain

	dec := json.NewDecoder(r)
	counts := make(DomainStat)
	var row struct{ Email string }

	for {
		row.Email = ""
		err := dec.Decode(&row)
		if errors.Is(err, io.EOF) {
			return counts, nil
		}

		if err != nil {
			return nil, fmt.Errorf("read user: %w", err)
		}

		_, host, ok := strings.Cut(row.Email, "@")
		if !ok || domain == "" {
			continue
		}

		start := len(host) - len(suffix)
		if strings.EqualFold(host, domain) || (start > 0 && strings.EqualFold(host[start:], suffix)) {
			counts[strings.ToLower(host)]++
		}
	}
}
