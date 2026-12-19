// Package awssign signs requests to Amazon's services, and to others that take the same signature (version 4).
package awssign

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type Credentials struct{ Region, Key, Secret, Token string }

// Sign adds the signature. A query is written again in the canonical form, so what is signed is what is sent.
func Sign(req *http.Request, service string, c Credentials, payloadHash string, now time.Time) {
	date := now.Format("20060102")
	timestamp := now.Format("20060102T150405Z")
	req.Header.Set("X-Amz-Date", timestamp)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)
	headers := "host:" + req.Host + "\n"
	signed := "host"
	if r := req.Header.Get("Range"); r != "" {
		headers += "range:" + r + "\n"
		signed += ";range"
	}
	headers += "x-amz-content-sha256:" + payloadHash + "\nx-amz-date:" + timestamp + "\n"
	signed += ";x-amz-content-sha256;x-amz-date"
	if c.Token != "" {
		req.Header.Set("X-Amz-Security-Token", c.Token)
		headers += "x-amz-security-token:" + c.Token + "\n"
		signed += ";x-amz-security-token"
	}
	query := CanonicalQuery(req.URL.Query())
	req.URL.RawQuery = query
	canonical := strings.Join([]string{req.Method, req.URL.EscapedPath(), query, headers, signed, payloadHash}, "\n")
	canonicalHash := sha256.Sum256([]byte(canonical))
	scope := date + "/" + c.Region + "/" + service + "/aws4_request"
	message := "AWS4-HMAC-SHA256\n" + timestamp + "\n" + scope + "\n" + hex.EncodeToString(canonicalHash[:])
	signingKey := mac(mac(mac(mac([]byte("AWS4"+c.Secret), date), c.Region), service), "aws4_request")
	signature := hex.EncodeToString(mac(signingKey, message))
	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+c.Key+"/"+scope+", SignedHeaders="+signed+", Signature="+signature)
}

func mac(key []byte, value string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(value))
	return h.Sum(nil)
}

// CanonicalQuery sorts the parameters and escapes everything but letters, digits and -_.~, as the signature needs.
func CanonicalQuery(values url.Values) string {
	type pair struct{ name, value string }
	pairs := []pair{}
	for name, list := range values {
		for _, value := range list {
			pairs = append(pairs, pair{escape(name), escape(value)})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].name != pairs[j].name {
			return pairs[i].name < pairs[j].name
		}
		return pairs[i].value < pairs[j].value
	})
	parts := make([]string, len(pairs))
	for i, p := range pairs {
		parts[i] = p.name + "=" + p.value
	}
	return strings.Join(parts, "&")
}

func escape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			b.WriteString("%" + strings.ToUpper(hex.EncodeToString([]byte{c})))
		}
	}
	return b.String()
}
