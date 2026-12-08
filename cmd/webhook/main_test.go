/*
Copyright 2024 The Tekton Authors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"os"
	"testing"
)

func TestGetWebhookSecretName(t *testing.T) {
	t.Run("unset defaults to webhook-certs", func(t *testing.T) {
		t.Setenv("WEBHOOK_SECRET_NAME", "")
		if err := os.Unsetenv("WEBHOOK_SECRET_NAME"); err != nil {
			t.Fatalf("os.Unsetenv failed: %v", err)
		}
		if got, want := getWebhookSecretName(), "webhook-certs"; got != want {
			t.Fatalf("getWebhookSecretName() = %q, want %q", got, want)
		}
	})

	t.Run("explicitly empty disables TLS secret", func(t *testing.T) {
		t.Setenv("WEBHOOK_SECRET_NAME", "")
		if got, want := getWebhookSecretName(), ""; got != want {
			t.Fatalf("getWebhookSecretName() = %q, want %q", got, want)
		}
	})

	t.Run("custom value is preserved", func(t *testing.T) {
		t.Setenv("WEBHOOK_SECRET_NAME", "custom-secret")
		if got, want := getWebhookSecretName(), "custom-secret"; got != want {
			t.Fatalf("getWebhookSecretName() = %q, want %q", got, want)
		}
	})
}
