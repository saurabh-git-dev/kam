package slack

import (
	"context"
	"net/http"
	"net/url"
	"slices"

	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

func SendLinkCode(ctx context.Context, client *http.Client, token, team, member, code string) error {
	var profile struct {
		User struct {
			ID        string   `json:"id"`
			TeamID    string   `json:"team_id"`
			Teams     []string `json:"teams"`
			Deleted   bool     `json:"deleted"`
			Suspended bool     `json:"suspended"`
			Bot       bool     `json:"is_bot"`
		} `json:"user"`
	}
	if err := kit.Call(ctx, client, token, http.MethodGet, "users.info?user="+url.QueryEscape(member), nil, &profile); err != nil {
		return err
	}
	user := profile.User
	if user.ID != member || user.Deleted || user.Suspended || user.Bot ||
		(user.TeamID != team && !slices.Contains(user.Teams, team)) {
		return kit.ErrMember
	}
	return kit.SendDM(ctx, client, token, member, support.H{
		"text": "Your " + product.Name + " linking code is `" + code + "`. Enter it in " + product.Name + " within 10 minutes. If you didn't request this code, you can ignore this message.",
	})
}
