// SPDX-FileCopyrightText: Copyright (c) 2026, NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package models

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/heavyai/webserver/internal/config"
	"github.com/heavyai/webserver/internal/db_thrift_client/heavy"
)

func TestAuthTokenRoundTrip(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	originalPrivateKey := config.Session.PrivateKey
	config.Session.PrivateKey = privateKey
	t.Cleanup(func() {
		config.Session.PrivateKey = originalPrivateKey
	})

	const (
		database  = "test_database"
		sessionID = heavy.TSessionId("test_session")
		username  = "test_user"
	)
	expiry := time.Now().Add(time.Hour).UTC()
	sessions := SessionsInfoMap{
		database: {
			Username:    username,
			SessionID:   sessionID,
			IdleTimeout: expiry,
			MaxTimeout:  expiry,
			DBName:      database,
		},
	}

	token, err := NewAuthToken(AuthTokenConfig{
		SessionsInfoMap:  sessions,
		Username:         username,
		MaxSessionExpiry: expiry,
	})
	if err != nil {
		t.Fatal(err)
	}

	e := echo.New()
	baseContext := e.NewContext(
		httptest.NewRequest(http.MethodGet, "/", nil),
		httptest.NewRecorder(),
	)
	context := &ImmerseReqContext{
		Context: baseContext,
		Claims: &ImmerseJWTClaims{
			SessionsInfoMap: SessionsInfoMap{},
		},
		DBName: database,
	}

	claims, session, err := token.Validate(context)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Username != username {
		t.Errorf("expected username %q, got %q", username, claims.Username)
	}
	if session.SessionID != sessionID {
		t.Errorf("expected session ID %q, got %q", sessionID, session.SessionID)
	}
}
