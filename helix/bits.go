package helix

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// BitsLeaderboard represents a bits leaderboard entry.
type BitsLeaderboard struct {
	UserID    string `json:"user_id"`
	UserLogin string `json:"user_login"`
	UserName  string `json:"user_name"`
	Rank      int    `json:"rank"`
	Score     int    `json:"score"`
}

// BitsLeaderboardResponse represents the response from GetBitsLeaderboard.
type BitsLeaderboardResponse struct {
	Data      []BitsLeaderboard `json:"data"`
	DateRange DateRange         `json:"date_range"`
	Total     int               `json:"total"`
}

// DateRange represents a date range. Twitch sends empty strings when the
// request has no started_at, which decode to unset values.
type DateRange struct {
	StartedAt NullableTime `json:"started_at"`
	EndedAt   NullableTime `json:"ended_at"`
}

// GetBitsLeaderboardParams contains parameters for GetBitsLeaderboard.
type GetBitsLeaderboardParams struct {
	Count     int       // Max entries (1-100)
	Period    string    // day, week, month, year, all
	StartedAt time.Time // Start of the date range
	UserID    string    // Filter to specific user
}

// GetBitsLeaderboard gets the bits leaderboard for a channel.
// Requires: bits:read scope.
func (c *Client) GetBitsLeaderboard(ctx context.Context, params *GetBitsLeaderboardParams) (*BitsLeaderboardResponse, error) {
	q := url.Values{}
	if params != nil {
		if params.Count > 0 {
			q.Set("count", strconv.Itoa(params.Count))
		}
		if params.Period != "" {
			q.Set("period", params.Period)
		}
		if !params.StartedAt.IsZero() {
			q.Set("started_at", params.StartedAt.Format(time.RFC3339))
		}
		if params.UserID != "" {
			q.Set("user_id", params.UserID)
		}
	}

	var resp BitsLeaderboardResponse
	if err := c.get(ctx, "/bits/leaderboard", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Cheermote represents a cheermote.
type Cheermote struct {
	Prefix       string          `json:"prefix"`
	Tiers        []CheermoteTier `json:"tiers"`
	Type         string          `json:"type"`
	Order        int             `json:"order"`
	LastUpdated  time.Time       `json:"last_updated"`
	IsCharitable bool            `json:"is_charitable"`
}

// CheermoteTier represents a tier of a cheermote.
type CheermoteTier struct {
	MinBits        int             `json:"min_bits"`
	ID             string          `json:"id"`
	Color          string          `json:"color"`
	Images         CheermoteImages `json:"images"`
	CanCheer       bool            `json:"can_cheer"`
	ShowInBitsCard bool            `json:"show_in_bits_card"`
}

// CheermoteImages contains the images for a cheermote tier.
type CheermoteImages struct {
	Dark  CheermoteTheme `json:"dark"`
	Light CheermoteTheme `json:"light"`
}

// CheermoteTheme contains themed cheermote images.
type CheermoteTheme struct {
	Animated map[string]string `json:"animated"`
	Static   map[string]string `json:"static"`
}

// GetCheermotes gets the cheermotes available to a broadcaster.
func (c *Client) GetCheermotes(ctx context.Context, broadcasterID string) (*Response[Cheermote], error) {
	q := url.Values{}
	if broadcasterID != "" {
		q.Set("broadcaster_id", broadcasterID)
	}

	var resp Response[Cheermote]
	if err := c.get(ctx, "/bits/cheermotes", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CustomPowerUp represents a broadcaster's custom Bits Power-up.
// The nested settings reuse the channel points reward types, which share the
// same JSON shape.
type CustomPowerUp struct {
	BroadcasterID                    string              `json:"broadcaster_id"`
	BroadcasterLogin                 string              `json:"broadcaster_login"`
	BroadcasterName                  string              `json:"broadcaster_name"`
	ID                               string              `json:"id"`
	Title                            string              `json:"title"`
	Prompt                           string              `json:"prompt"`
	Bits                             int                 `json:"bits"`
	Image                            *RewardImage        `json:"image,omitempty"` // null if the broadcaster didn't upload images
	DefaultImage                     RewardImage         `json:"default_image"`
	BackgroundColor                  string              `json:"background_color"`
	IsEnabled                        bool                `json:"is_enabled"`
	IsUserInputRequired              bool                `json:"is_user_input_required"`
	MaxPerStreamSetting              MaxPerStream        `json:"max_per_stream_setting"`
	MaxPerUserPerStreamSetting       MaxPerUserPerStream `json:"max_per_user_per_stream_setting"`
	GlobalCooldownSetting            GlobalCooldown      `json:"global_cooldown_setting"`
	IsPaused                         bool                `json:"is_paused"`
	IsInStock                        bool                `json:"is_in_stock"`
	RedemptionsRedeemedCurrentStream int                 `json:"redemptions_redeemed_current_stream,omitempty"` // null if not live or no per-stream limit
	CooldownExpiresAt                *time.Time          `json:"cooldown_expires_at,omitempty"`                 // null when not in cooldown
}

// Custom Power-up limits enforced by Twitch. The client does not check these
// before sending a request; Twitch rejects out-of-range values with a
// 400 Bad Request, returned as an *APIError.
const (
	// MaxCustomPowerUpsPerChannel is the most Custom Power-ups (enabled and
	// disabled) a channel may have. It is also the most IDs GetCustomPowerUp
	// accepts.
	MaxCustomPowerUpsPerChannel = 50
	// MaxCustomPowerUpTitleLength is the most characters in a title. Titles
	// must also be unique (case-insensitive) within the channel.
	MaxCustomPowerUpTitleLength = 45
	// MaxCustomPowerUpPromptLength is the most characters in a prompt.
	MaxCustomPowerUpPromptLength = 200
	// MinCustomPowerUpBits and MaxCustomPowerUpBits bound the Bits price.
	MinCustomPowerUpBits = 10
	MaxCustomPowerUpBits = 10000
	// MaxCustomPowerUpGlobalCooldownSeconds is the longest global cooldown
	// (7 days). The minimum is 1 second.
	MaxCustomPowerUpGlobalCooldownSeconds = 604800
)

// GetCustomPowerUpParams contains parameters for GetCustomPowerUp.
type GetCustomPowerUpParams struct {
	BroadcasterID string   // Required. Must match the user ID in a user access token
	IDs           []string // Filter by Power-up IDs (max 50)
	// OnlyManageableRewards returns only the Custom Power-ups the calling app
	// (identified by the Client-Id header) may update or delete.
	OnlyManageableRewards bool
}

// GetCustomPowerUp gets the broadcaster's Custom Power-ups.
// Requires: a user access token with the bits:read or channel:manage:power_ups
// scope, or an app access token where the broadcaster has granted the app
// either scope.
func (c *Client) GetCustomPowerUp(ctx context.Context, params *GetCustomPowerUpParams) (*Response[CustomPowerUp], error) {
	q := url.Values{}
	q.Set("broadcaster_id", params.BroadcasterID)
	for _, id := range params.IDs {
		q.Add("id", id)
	}
	if params.OnlyManageableRewards {
		q.Set("only_manageable_rewards", "true")
	}

	var resp Response[CustomPowerUp]
	if err := c.get(ctx, "/bits/custom_power_ups", q, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateCustomPowerUpParams contains parameters for CreateCustomPowerUp.
// Optional fields left nil (or empty) use Twitch's defaults.
type CreateCustomPowerUpParams struct {
	BroadcasterID string `json:"-"`     // Required. Must match the user ID in a user access token
	Title         string `json:"title"` // Required. 1-45 characters, unique (case-insensitive) in the channel
	Bits          int    `json:"bits"`  // Required. 10-10,000
	// Prompt is shown to the viewer when IsUserInputRequired is true
	// (max 200 characters).
	Prompt string `json:"prompt,omitempty"`
	// IsEnabled defaults to true.
	IsEnabled *bool `json:"is_enabled,omitempty"`
	// BackgroundColor is a hex color such as "#9147FF"; Twitch picks one at
	// random if empty.
	BackgroundColor              string `json:"background_color,omitempty"`
	IsUserInputRequired          *bool  `json:"is_user_input_required,omitempty"`
	IsMaxPerStreamEnabled        *bool  `json:"is_max_per_stream_enabled,omitempty"`
	MaxPerStream                 *int   `json:"max_per_stream,omitempty"` // Min 1
	IsMaxPerUserPerStreamEnabled *bool  `json:"is_max_per_user_per_stream_enabled,omitempty"`
	MaxPerUserPerStream          *int   `json:"max_per_user_per_stream,omitempty"` // Min 1
	IsGlobalCooldownEnabled      *bool  `json:"is_global_cooldown_enabled,omitempty"`
	GlobalCooldownSeconds        *int   `json:"global_cooldown_seconds,omitempty"` // 1-604,800
}

// CreateCustomPowerUp creates a Custom Power-up in the broadcaster's channel.
// Custom Power-ups are only available on monetized channels, and a channel
// may have at most 50 (MaxCustomPowerUpsPerChannel). Only the app that
// creates a Custom Power-up may later update or delete it.
// Twitch marks this endpoint as open beta.
// Requires: a user access token with the channel:manage:power_ups scope, or
// an app access token where the broadcaster has granted the app that scope.
func (c *Client) CreateCustomPowerUp(ctx context.Context, params *CreateCustomPowerUpParams) (*CustomPowerUp, error) {
	q := url.Values{}
	q.Set("broadcaster_id", params.BroadcasterID)

	var resp Response[CustomPowerUp]
	if err := c.post(ctx, "/bits/custom_power_ups", q, params, &resp); err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, nil
	}
	return &resp.Data[0], nil
}

// UpdateCustomPowerUpParams contains parameters for UpdateCustomPowerUp.
// Only non-nil (or non-empty) fields are sent, so only those are changed.
type UpdateCustomPowerUpParams struct {
	BroadcasterID string `json:"-"` // Required. Must match the user ID in a user access token
	ID            string `json:"-"` // Required. The Custom Power-up to update
	IsPaused      *bool  `json:"is_paused,omitempty"`
	Title         string `json:"title,omitempty"` // 1-45 characters, unique (case-insensitive) in the channel
	Bits          *int   `json:"bits,omitempty"`  // 10-10,000
	// Prompt is a pointer so it can be cleared: set it to a pointer to "".
	Prompt                       *string `json:"prompt,omitempty"`
	IsEnabled                    *bool   `json:"is_enabled,omitempty"`
	BackgroundColor              string  `json:"background_color,omitempty"` // Hex, e.g. "#9147FF"
	IsUserInputRequired          *bool   `json:"is_user_input_required,omitempty"`
	IsMaxPerStreamEnabled        *bool   `json:"is_max_per_stream_enabled,omitempty"`
	MaxPerStream                 *int    `json:"max_per_stream,omitempty"` // Required when enabling IsMaxPerStreamEnabled; min 1
	IsMaxPerUserPerStreamEnabled *bool   `json:"is_max_per_user_per_stream_enabled,omitempty"`
	MaxPerUserPerStream          *int    `json:"max_per_user_per_stream,omitempty"` // Required when enabling IsMaxPerUserPerStreamEnabled; min 1
	IsGlobalCooldownEnabled      *bool   `json:"is_global_cooldown_enabled,omitempty"`
	GlobalCooldownSeconds        *int    `json:"global_cooldown_seconds,omitempty"` // Required when enabling IsGlobalCooldownEnabled; 1-604,800
}

// UpdateCustomPowerUp updates a Custom Power-up. Only the app that created
// the Custom Power-up may update it; other apps get 403 Forbidden.
// Twitch marks this endpoint as open beta.
// Requires: a user access token with the channel:manage:power_ups scope, or
// an app access token where the broadcaster has granted the app that scope.
func (c *Client) UpdateCustomPowerUp(ctx context.Context, params *UpdateCustomPowerUpParams) (*CustomPowerUp, error) {
	q := url.Values{}
	q.Set("broadcaster_id", params.BroadcasterID)
	q.Set("id", params.ID)

	var resp Response[CustomPowerUp]
	if err := c.patch(ctx, "/bits/custom_power_ups", q, params, &resp); err != nil {
		return nil, err
	}
	if len(resp.Data) == 0 {
		return nil, nil
	}
	return &resp.Data[0], nil
}

// DeleteCustomPowerUp deletes a Custom Power-up, removing it from the channel
// if it is currently available. Only the app that created the Custom Power-up
// may delete it; other apps get 403 Forbidden.
// Twitch marks this endpoint as open beta.
// Requires: a user access token with the channel:manage:power_ups scope, or
// an app access token where the broadcaster has granted the app that scope.
func (c *Client) DeleteCustomPowerUp(ctx context.Context, broadcasterID, powerUpID string) error {
	q := url.Values{}
	q.Set("broadcaster_id", broadcasterID)
	q.Set("id", powerUpID)

	return c.delete(ctx, "/bits/custom_power_ups", q, nil)
}
