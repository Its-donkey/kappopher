package helix

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"
)

func TestClient_GetBitsLeaderboard(t *testing.T) {
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bits/leaderboard" {
			t.Errorf("expected /bits/leaderboard, got %s", r.URL.Path)
		}

		resp := BitsLeaderboardResponse{
			Data: []BitsLeaderboard{
				{UserID: "1", UserLogin: "topchatter", UserName: "Top Chatter", Rank: 1, Score: 10000},
				{UserID: "2", UserLogin: "second", UserName: "Second Place", Rank: 2, Score: 5000},
				{UserID: "3", UserLogin: "third", UserName: "Third Place", Rank: 3, Score: 2500},
			},
			DateRange: DateRange{
				StartedAt: NewNullableTime(time.Now().Add(-7 * 24 * time.Hour)),
				EndedAt:   NewNullableTime(time.Now()),
			},
			Total: 3,
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	defer server.Close()

	resp, err := client.GetBitsLeaderboard(context.Background(), nil)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Data) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(resp.Data))
	}
	if resp.Data[0].Score != 10000 {
		t.Errorf("expected score 10000, got %d", resp.Data[0].Score)
	}
	if resp.Total != 3 {
		t.Errorf("expected total 3, got %d", resp.Total)
	}
}

func TestClient_GetBitsLeaderboard_WithParams(t *testing.T) {
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		period := r.URL.Query().Get("period")
		if period != "week" {
			t.Errorf("expected period=week, got %s", period)
		}

		userID := r.URL.Query().Get("user_id")
		if userID != "12345" {
			t.Errorf("expected user_id=12345, got %s", userID)
		}

		resp := BitsLeaderboardResponse{
			Data: []BitsLeaderboard{
				{UserID: "12345", UserLogin: "specific", UserName: "Specific User", Rank: 5, Score: 1000},
			},
			Total: 1,
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	defer server.Close()

	resp, err := client.GetBitsLeaderboard(context.Background(), &GetBitsLeaderboardParams{
		Period: "week",
		UserID: "12345",
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Data) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(resp.Data))
	}
}

func TestClient_GetBitsLeaderboard_WithStartTime(t *testing.T) {
	startTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		startedAt := r.URL.Query().Get("started_at")
		if startedAt == "" {
			t.Error("expected started_at to be set")
		}

		resp := BitsLeaderboardResponse{
			Data: []BitsLeaderboard{},
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	defer server.Close()

	_, err := client.GetBitsLeaderboard(context.Background(), &GetBitsLeaderboardParams{
		StartedAt: startTime,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_GetCheermotes(t *testing.T) {
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bits/cheermotes" {
			t.Errorf("expected /bits/cheermotes, got %s", r.URL.Path)
		}

		broadcasterID := r.URL.Query().Get("broadcaster_id")
		if broadcasterID != "12345" {
			t.Errorf("expected broadcaster_id=12345, got %s", broadcasterID)
		}

		resp := Response[Cheermote]{
			Data: []Cheermote{
				{
					Prefix:       "Cheer",
					Type:         "global_first_party",
					Order:        1,
					LastUpdated:  time.Now(),
					IsCharitable: false,
					Tiers: []CheermoteTier{
						{
							MinBits:        1,
							ID:             "1",
							Color:          "#979797",
							CanCheer:       true,
							ShowInBitsCard: true,
							Images: CheermoteImages{
								Dark: CheermoteTheme{
									Animated: map[string]string{
										"1":   "https://example.com/1.gif",
										"1.5": "https://example.com/1.5.gif",
									},
									Static: map[string]string{
										"1":   "https://example.com/1.png",
										"1.5": "https://example.com/1.5.png",
									},
								},
								Light: CheermoteTheme{
									Animated: map[string]string{},
									Static:   map[string]string{},
								},
							},
						},
						{
							MinBits: 100,
							ID:      "100",
							Color:   "#9c3ee8",
						},
					},
				},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	defer server.Close()

	resp, err := client.GetCheermotes(context.Background(), "12345")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Data) != 1 {
		t.Fatalf("expected 1 cheermote, got %d", len(resp.Data))
	}
	if resp.Data[0].Prefix != "Cheer" {
		t.Errorf("expected prefix Cheer, got %s", resp.Data[0].Prefix)
	}
	if len(resp.Data[0].Tiers) != 2 {
		t.Errorf("expected 2 tiers, got %d", len(resp.Data[0].Tiers))
	}
}

func TestClient_GetCustomPowerUp(t *testing.T) {
	// Official Twitch example response from
	// https://dev.twitch.tv/docs/api/reference#get-custom-power-up
	const body = `{
		"data": [{
			"broadcaster_name": "torpedo09",
			"broadcaster_login": "torpedo09",
			"broadcaster_id": "274637212",
			"id": "92af127c-7326-4483-a52b-b0da0be61c02",
			"image": null,
			"background_color": "#00FF00",
			"is_enabled": true,
			"bits": 100,
			"title": "game analysis",
			"prompt": "",
			"is_user_input_required": false,
			"max_per_stream_setting": {"is_enabled": false, "max_per_stream": 0},
			"max_per_user_per_stream_setting": {"is_enabled": false, "max_per_user_per_stream": 0},
			"global_cooldown_setting": {"is_enabled": false, "global_cooldown_seconds": 0},
			"is_paused": false,
			"is_in_stock": true,
			"default_image": {
				"url_1x": "https://static-cdn.jtvnw.net/x-28x28.png",
				"url_2x": "https://static-cdn.jtvnw.net/x-56x56.png",
				"url_4x": "https://static-cdn.jtvnw.net/x-112x112.png"
			},
			"redemptions_redeemed_current_stream": null,
			"cooldown_expires_at": null
		}]
	}`

	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bits/custom_power_ups" {
			t.Errorf("expected /bits/custom_power_ups, got %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("broadcaster_id"); got != "274637212" {
			t.Errorf("expected broadcaster_id=274637212, got %s", got)
		}
		if ids := r.URL.Query()["id"]; len(ids) != 1 || ids[0] != "92af127c-7326-4483-a52b-b0da0be61c02" {
			t.Errorf("expected single id query param, got %v", ids)
		}
		_, _ = w.Write([]byte(body))
	})
	defer server.Close()

	resp, err := client.GetCustomPowerUp(context.Background(), &GetCustomPowerUpParams{
		BroadcasterID: "274637212",
		IDs:           []string{"92af127c-7326-4483-a52b-b0da0be61c02"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Data) != 1 {
		t.Fatalf("expected 1 power-up, got %d", len(resp.Data))
	}
	pu := resp.Data[0]
	if pu.ID != "92af127c-7326-4483-a52b-b0da0be61c02" || pu.Bits != 100 || pu.Title != "game analysis" {
		t.Errorf("core fields not decoded: %+v", pu)
	}
	if pu.Image != nil {
		t.Errorf("Image = %+v, want nil for null image", pu.Image)
	}
	if pu.DefaultImage.URL1x != "https://static-cdn.jtvnw.net/x-28x28.png" {
		t.Errorf("DefaultImage.URL1x = %q", pu.DefaultImage.URL1x)
	}
	if pu.GlobalCooldownSetting.IsEnabled || pu.MaxPerStreamSetting.MaxPerStream != 0 {
		t.Errorf("settings not decoded: %+v", pu)
	}
	if pu.CooldownExpiresAt != nil {
		t.Errorf("CooldownExpiresAt = %v, want nil", pu.CooldownExpiresAt)
	}
}

func TestClient_GetCheermotes_Global(t *testing.T) {
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		broadcasterID := r.URL.Query().Get("broadcaster_id")
		if broadcasterID != "" {
			t.Errorf("expected no broadcaster_id, got %s", broadcasterID)
		}

		resp := Response[Cheermote]{
			Data: []Cheermote{
				{Prefix: "Cheer", Type: "global_first_party"},
				{Prefix: "BibleThump", Type: "global_third_party"},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	defer server.Close()

	resp, err := client.GetCheermotes(context.Background(), "")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Data) != 2 {
		t.Fatalf("expected 2 cheermotes, got %d", len(resp.Data))
	}
}

func TestClient_GetBitsLeaderboard_NilParams(t *testing.T) {
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		resp := BitsLeaderboardResponse{
			Data:  []BitsLeaderboard{},
			Total: 0,
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	defer server.Close()

	_, err := client.GetBitsLeaderboard(context.Background(), nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_GetBitsLeaderboard_WithCount(t *testing.T) {
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		count := r.URL.Query().Get("count")
		if count == "" {
			t.Error("expected count to be set")
		}

		resp := BitsLeaderboardResponse{
			Data:  []BitsLeaderboard{},
			Total: 0,
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	defer server.Close()

	_, err := client.GetBitsLeaderboard(context.Background(), &GetBitsLeaderboardParams{
		Count: 10,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_GetBitsLeaderboard_Error(t *testing.T) {
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(ErrorResponse{
			Error:   "Unauthorized",
			Status:  401,
			Message: "Invalid access token",
		})
	})
	defer server.Close()

	_, err := client.GetBitsLeaderboard(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestClient_GetCheermotes_Error(t *testing.T) {
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(ErrorResponse{
			Error:   "Unauthorized",
			Status:  401,
			Message: "Invalid access token",
		})
	})
	defer server.Close()

	_, err := client.GetCheermotes(context.Background(), "12345")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// testCustomPowerUp mirrors Twitch's Create Custom Power-up response example
// (https://dev.twitch.tv/docs/api/reference/bits#create-custom-power-up).
func testCustomPowerUp() CustomPowerUp {
	return CustomPowerUp{
		BroadcasterID:    "141981764",
		BroadcasterLogin: "twitchdev",
		BroadcasterName:  "TwitchDev",
		ID:               "92af127c-7326-4483-a52b-b0da0be61c02",
		Title:            "Alert the Horde",
		Bits:             100,
		DefaultImage: RewardImage{
			URL1x: "https://static-cdn.jtvnw.net/twilight-static-assets/Default-Power-up-Line-Lightshade-28x28.png",
			URL2x: "https://static-cdn.jtvnw.net/twilight-static-assets/Default-Power-up-Line-Lightshade-56x56.png",
			URL4x: "https://static-cdn.jtvnw.net/twilight-static-assets/Default-Power-up-Line-Lightshade-112x112.png",
		},
		BackgroundColor: "#9147FF",
		IsEnabled:       true,
		IsInStock:       true,
	}
}

func writeCustomPowerUps(w http.ResponseWriter, pus ...CustomPowerUp) {
	_ = json.NewEncoder(w).Encode(Response[CustomPowerUp]{Data: pus})
}

func writeAPIError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorResponse{Error: http.StatusText(status), Status: status, Message: message})
}

func TestClient_GetCustomPowerUp_OnlyManageableRewards(t *testing.T) {
	for _, tc := range []struct {
		name string
		only bool
	}{
		{"set", true},
		{"unset", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if tc.only && q.Get("only_manageable_rewards") != "true" {
					t.Errorf("only_manageable_rewards = %q, want true", q.Get("only_manageable_rewards"))
				}
				if !tc.only && q.Has("only_manageable_rewards") {
					t.Error("only_manageable_rewards should be omitted when false")
				}
				writeCustomPowerUps(w, testCustomPowerUp())
			})
			defer server.Close()

			resp, err := client.GetCustomPowerUp(context.Background(), &GetCustomPowerUpParams{
				BroadcasterID:         "141981764",
				OnlyManageableRewards: tc.only,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(resp.Data) != 1 || resp.Data[0].ID != testCustomPowerUp().ID {
				t.Errorf("unexpected data: %+v", resp.Data)
			}
		})
	}
}

func TestClient_CreateCustomPowerUp(t *testing.T) {
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/bits/custom_power_ups" {
			t.Errorf("expected /bits/custom_power_ups, got %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("broadcaster_id"); got != "141981764" {
			t.Errorf("expected broadcaster_id=141981764, got %s", got)
		}

		var body CreateCustomPowerUpParams
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decoding request body: %v", err)
		}
		if body.BroadcasterID != "" {
			t.Errorf("broadcaster_id leaked into body: %q", body.BroadcasterID)
		}
		if body.Title != "Alert the Horde" || body.Bits != 100 {
			t.Errorf("required fields = %q/%d", body.Title, body.Bits)
		}
		if body.IsEnabled == nil || *body.IsEnabled {
			t.Errorf("IsEnabled = %v, want false", body.IsEnabled)
		}
		// Unset options must be omitted so Twitch applies its defaults.
		if body.Prompt != "" || body.BackgroundColor != "" || body.IsUserInputRequired != nil ||
			body.IsMaxPerStreamEnabled != nil || body.MaxPerStream != nil ||
			body.IsMaxPerUserPerStreamEnabled != nil || body.MaxPerUserPerStream != nil ||
			body.IsGlobalCooldownEnabled != nil || body.GlobalCooldownSeconds != nil {
			t.Errorf("unset options were sent: %+v", body)
		}

		pu := testCustomPowerUp()
		pu.IsEnabled = false
		writeCustomPowerUps(w, pu)
	})
	defer server.Close()

	disabled := false
	pu, err := client.CreateCustomPowerUp(context.Background(), &CreateCustomPowerUpParams{
		BroadcasterID: "141981764",
		Title:         "Alert the Horde",
		Bits:          100,
		IsEnabled:     &disabled,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := testCustomPowerUp()
	want.IsEnabled = false
	if pu == nil || pu.ID != want.ID || pu.Title != want.Title || pu.Bits != want.Bits ||
		pu.IsEnabled || pu.BackgroundColor != want.BackgroundColor || pu.DefaultImage != want.DefaultImage {
		t.Errorf("got %+v, want %+v", pu, want)
	}
	if pu.Image != nil || pu.CooldownExpiresAt != nil {
		t.Errorf("nullable fields should be nil: %+v", pu)
	}
}

func TestClient_CreateCustomPowerUp_AllOptions(t *testing.T) {
	yes := true
	maxPerStream, maxPerUser, cooldown := 5, 1, MaxCustomPowerUpGlobalCooldownSeconds
	params := &CreateCustomPowerUpParams{
		BroadcasterID:                "141981764",
		Title:                        "Hydrate",
		Bits:                         MaxCustomPowerUpBits,
		Prompt:                       "What should I drink?",
		IsEnabled:                    &yes,
		BackgroundColor:              "#00E5CB",
		IsUserInputRequired:          &yes,
		IsMaxPerStreamEnabled:        &yes,
		MaxPerStream:                 &maxPerStream,
		IsMaxPerUserPerStreamEnabled: &yes,
		MaxPerUserPerStream:          &maxPerUser,
		IsGlobalCooldownEnabled:      &yes,
		GlobalCooldownSeconds:        &cooldown,
	}

	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		var body CreateCustomPowerUpParams
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decoding request body: %v", err)
		}
		body.BroadcasterID = params.BroadcasterID // sent as a query param, not in the body
		if !reflect.DeepEqual(&body, params) {
			t.Errorf("body = %+v, want %+v", body, *params)
		}

		pu := testCustomPowerUp()
		pu.Title, pu.Bits, pu.Prompt = body.Title, body.Bits, body.Prompt
		pu.IsUserInputRequired = true
		pu.MaxPerStreamSetting = MaxPerStream{IsEnabled: true, MaxPerStream: maxPerStream}
		pu.MaxPerUserPerStreamSetting = MaxPerUserPerStream{IsEnabled: true, MaxPerUserPerStream: maxPerUser}
		pu.GlobalCooldownSetting = GlobalCooldown{IsEnabled: true, GlobalCooldownSeconds: cooldown}
		writeCustomPowerUps(w, pu)
	})
	defer server.Close()

	pu, err := client.CreateCustomPowerUp(context.Background(), params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !pu.MaxPerStreamSetting.IsEnabled || pu.MaxPerStreamSetting.MaxPerStream != maxPerStream ||
		pu.MaxPerUserPerStreamSetting.MaxPerUserPerStream != maxPerUser ||
		pu.GlobalCooldownSetting.GlobalCooldownSeconds != cooldown {
		t.Errorf("settings not decoded: %+v", pu)
	}
}

func TestClient_CreateCustomPowerUp_EmptyData(t *testing.T) {
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		writeCustomPowerUps(w)
	})
	defer server.Close()

	pu, err := client.CreateCustomPowerUp(context.Background(), &CreateCustomPowerUpParams{
		BroadcasterID: "141981764", Title: "x", Bits: MinCustomPowerUpBits,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pu != nil {
		t.Errorf("expected nil for empty data, got %+v", pu)
	}
}

func TestClient_CreateCustomPowerUp_LimitError(t *testing.T) {
	// Twitch enforces the limits server-side; the client surfaces its 400.
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		writeAPIError(w, http.StatusBadRequest, "The bits field must be a minimum of 10 and a maximum of 10,000.")
	})
	defer server.Close()

	pu, err := client.CreateCustomPowerUp(context.Background(), &CreateCustomPowerUpParams{
		BroadcasterID: "141981764", Title: "Too cheap", Bits: MinCustomPowerUpBits - 1,
	})
	if pu != nil {
		t.Errorf("expected nil Power-up on error, got %+v", pu)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 *APIError, got %T: %v", err, err)
	}
}

func TestClient_UpdateCustomPowerUp(t *testing.T) {
	want := testCustomPowerUp()

	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Errorf("expected PATCH, got %s", r.Method)
		}
		if r.URL.Path != "/bits/custom_power_ups" {
			t.Errorf("expected /bits/custom_power_ups, got %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("broadcaster_id") != want.BroadcasterID || q.Get("id") != want.ID {
			t.Errorf("unexpected query: %s", r.URL.RawQuery)
		}

		var body UpdateCustomPowerUpParams
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decoding request body: %v", err)
		}
		if body.BroadcasterID != "" || body.ID != "" {
			t.Errorf("query params leaked into body: %+v", body)
		}
		if body.IsEnabled == nil || *body.IsEnabled || body.IsPaused == nil || !*body.IsPaused ||
			body.Bits == nil || *body.Bits != 250 {
			t.Errorf("set fields not sent: %+v", body)
		}
		// A pointer to "" is sent, so the prompt can be cleared.
		if body.Prompt == nil || *body.Prompt != "" {
			t.Errorf("Prompt = %v, want pointer to empty string", body.Prompt)
		}
		// Everything else is left out so it stays unchanged.
		if body.Title != "" || body.BackgroundColor != "" || body.IsUserInputRequired != nil ||
			body.IsMaxPerStreamEnabled != nil || body.MaxPerStream != nil ||
			body.IsMaxPerUserPerStreamEnabled != nil || body.MaxPerUserPerStream != nil ||
			body.IsGlobalCooldownEnabled != nil || body.GlobalCooldownSeconds != nil {
			t.Errorf("unset fields were sent: %+v", body)
		}

		pu := want
		pu.IsEnabled, pu.IsPaused, pu.Bits = false, true, 250
		writeCustomPowerUps(w, pu)
	})
	defer server.Close()

	no, yes, bits, empty := false, true, 250, ""
	pu, err := client.UpdateCustomPowerUp(context.Background(), &UpdateCustomPowerUpParams{
		BroadcasterID: want.BroadcasterID,
		ID:            want.ID,
		IsEnabled:     &no,
		IsPaused:      &yes,
		Bits:          &bits,
		Prompt:        &empty,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pu == nil || pu.ID != want.ID || pu.IsEnabled || !pu.IsPaused || pu.Bits != 250 {
		t.Errorf("unexpected Power-up: %+v", pu)
	}
}

func TestClient_UpdateCustomPowerUp_NotOwner(t *testing.T) {
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		writeAPIError(w, http.StatusForbidden, "The ID in the Client-Id header must match the client ID used to create the Custom Power-up.")
	})
	defer server.Close()

	_, err := client.UpdateCustomPowerUp(context.Background(), &UpdateCustomPowerUpParams{
		BroadcasterID: "141981764", ID: "pu-1", Title: "Renamed",
	})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 *APIError, got %T: %v", err, err)
	}
}

func TestClient_DeleteCustomPowerUp(t *testing.T) {
	pu := testCustomPowerUp()
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/bits/custom_power_ups" {
			t.Errorf("expected /bits/custom_power_ups, got %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("broadcaster_id") != pu.BroadcasterID || q.Get("id") != pu.ID {
			t.Errorf("unexpected query: %s", r.URL.RawQuery)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	defer server.Close()

	if err := client.DeleteCustomPowerUp(context.Background(), pu.BroadcasterID, pu.ID); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_DeleteCustomPowerUp_NotFound(t *testing.T) {
	client, server := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		writeAPIError(w, http.StatusNotFound, "The Custom Power-up specified in the id query parameter was not found.")
	})
	defer server.Close()

	err := client.DeleteCustomPowerUp(context.Background(), "141981764", "missing")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 *APIError, got %T: %v", err, err)
	}
}
