package auth

import (
	"context"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

type GoogleAuth struct{
	Config *oauth2.Config
	Verifier *oidc.IDTokenVerifier
	DB *pgxpool.Pool
}

func NewGoogleAuth(ctx context.Context, clientID, clientSecret, redirectURL string,pool *pgxpool.Pool) (*GoogleAuth, error){
	provider, err := oidc.NewProvider(ctx,"https://accounts.google.com")
	if err!=nil{
		return nil,fmt.Errorf("Error in initializing google oidc provider : %w",err)
	}

	config := &oauth2.Config{
		ClientID: clientID,
		ClientSecret: clientSecret,
		RedirectURL: redirectURL,
		Endpoint: provider.Endpoint(),
		Scopes: []string{
			oidc.ScopeOpenID,
			"email",
			"profile",
		},
	}

	verifier := provider.Verifier(&oidc.Config{
		ClientID: clientID,
	})

	return &GoogleAuth{
		Config: config,
		Verifier: verifier,
		DB: pool,
	},nil
}

