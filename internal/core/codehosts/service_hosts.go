package codehosts

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/provider"
	"kam/internal/core/codehosts/queries"
)

func CodeHostTokenScope(id uuid.UUID) []byte { return []byte("code-host:" + id.String()) }

func CodeHostSecretScope(id uuid.UUID) []byte { return []byte("code-host-secret:" + id.String()) }

// RepositorySecret is the secret of the webhook of one repository. It is made from the secret of the host, which stays
// encrypted, so whoever can read the webhook of one repository cannot sign messages for another.
func RepositorySecret(hostSecret []byte, repositoryID int64) string {
	mac := hmac.New(sha256.New, hostSecret)
	mac.Write([]byte("repository:" + strconv.FormatInt(repositoryID, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

func HookAddress(origin string, host uuid.UUID, repositoryID int64) string {
	return fmt.Sprintf("%s/api/webhooks/code/%s/%d", origin, host, repositoryID)
}

func CodeHostAccountScope(id, person uuid.UUID) []byte {
	return []byte("code-host-account:" + id.String() + ":" + person.String())
}

// Sealed are the saved secrets of code hosts. A host reached through an app has none here: its integration keeps them.
func (s Service) Sealed(ctx context.Context) ([]provider.Sealed, error) {
	hosts, err := s.Queries.CodeHosts(ctx)
	if err != nil {
		return nil, err
	}
	var sealed []provider.Sealed
	for _, row := range hosts {
		sealed = append(sealed, provider.Sealed{What: "The token of the code host " + row.Name, Value: row.EncryptedToken, Scope: CodeHostTokenScope(row.ID)},
			provider.Sealed{What: "The webhook secret of the code host " + row.Name + " (remove the host and connect it again)", Value: row.EncryptedSecret, Scope: CodeHostSecretScope(row.ID)})
	}
	accounts, err := s.Queries.SealedCodeHostAccounts(ctx)
	for _, row := range accounts {
		sealed = append(sealed, provider.Sealed{What: "People's own tokens for code hosts", Value: row.EncryptedToken, Scope: CodeHostAccountScope(row.HostID, row.PersonID)})
	}
	return sealed, err
}

func CodeHostContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, 12*time.Second)
}

// OpenCodeHost uses the token of the admin, which is only for setup. It never shows anything to other people.
func (s Service) OpenCodeHost(row queries.CodeHost) (codehost.Host, error) {
	token, err := s.IntegrationCipher.Open(nil, nil, row.EncryptedToken, CodeHostTokenScope(row.ID))
	if err != nil {
		return nil, err
	}
	return codehost.Open(row.Kind, row.Address, string(token))
}

func CodeHostAccount(ctx context.Context, kind, address, token string) (codehost.Account, error) {
	host, err := codehost.Open(kind, address, token)
	if err != nil {
		return codehost.Account{}, err
	}
	account, err := host.Account(ctx)
	if err == nil {
		// Without this right every link would stay hidden, and nobody would know why.
		_, err = host.Repositories(ctx)
	}
	return account, err
}

// Unwatch takes the webhook away. The host may be gone, so a failure does not stop what the admin does.
func Unwatch(ctx context.Context, host codehost.Host, id, hook int64) bool {
	repo, err := host.Repository(ctx, id) // It may have another name now.
	return err == nil && host.Unwatch(ctx, repo.Path, hook) == nil
}
