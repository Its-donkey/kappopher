---
layout: default
title: Bits API
description: Retrieve Bits leaderboards and cheermotes, and manage Custom Power-ups for Twitch channels.
---

## GetBitsLeaderboard

Get the Bits leaderboard for the authenticated broadcaster.

**Requires:** `bits:read` scope

```go
// Get top 10 users for the current week
resp, err := client.GetBitsLeaderboard(ctx, &helix.GetBitsLeaderboardParams{
    Count:  10,
    Period: "week",
})

// Get top 100 users for all time
resp, err = client.GetBitsLeaderboard(ctx, &helix.GetBitsLeaderboardParams{
    Count:  100,
    Period: "all",
})

// Get leaderboard for a specific time period
resp, err = client.GetBitsLeaderboard(ctx, &helix.GetBitsLeaderboardParams{
    Count:     20,
    Period:    "month",
    StartedAt: "2023-01-01T00:00:00Z",
})

// Get leaderboard for a specific user
resp, err = client.GetBitsLeaderboard(ctx, &helix.GetBitsLeaderboardParams{
    UserID: "12345",
    Period: "year",
})

for _, entry := range resp.Data {
    fmt.Printf("#%d: %s - %d bits\n", entry.Rank, entry.UserName, entry.Score)
}
```

**Parameters:**
- `Count` (int): Maximum number of results (1-100)
- `Period` (string): Time period for the leaderboard (`day`, `week`, `month`, `year`, or `all`)
- `StartedAt` (string, optional): Timestamp for the period start
- `UserID` (string, optional): Filter to a specific user

**Sample Response:**
```json
{
  "data": [
    {
      "user_id": "158010205",
      "user_login": "tundra",
      "user_name": "Tundra",
      "rank": 1,
      "score": 12543
    },
    {
      "user_id": "7168163",
      "user_login": "topramens",
      "user_name": "TopRamens",
      "rank": 2,
      "score": 6900
    },
    {
      "user_id": "160942421",
      "user_login": "jadio",
      "user_name": "Jadio",
      "rank": 3,
      "score": 6240
    }
  ],
  "date_range": {
    "started_at": "2025-12-04T00:00:00Z",
    "ended_at": "2025-12-11T00:00:00Z"
  },
  "total": 3
}
```

## GetCheermotes

Get the list of available Cheermotes for a channel or globally.

**No authentication required**

```go
// Get global cheermotes
resp, err := client.GetCheermotes(ctx, nil)

// Get cheermotes for a specific broadcaster
resp, err = client.GetCheermotes(ctx, &helix.GetCheermotesParams{
    BroadcasterID: "12345",
})

for _, cheermote := range resp.Data {
    fmt.Printf("Cheermote: %s (prefix: %s)\n", cheermote.Type, cheermote.Prefix)
    for _, tier := range cheermote.Tiers {
        fmt.Printf("  Tier %d: min %d bits - %s\n", tier.ID, tier.MinBits, tier.Color)
    }
}
```

**Parameters:**
- `BroadcasterID` (string, optional): Get cheermotes available for this broadcaster (includes custom cheermotes)

**Sample Response:**
```json
{
  "data": [
    {
      "prefix": "Cheer",
      "tiers": [
        {
          "min_bits": 1,
          "id": "1",
          "color": "#979797",
          "images": {
            "dark": {
              "animated": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/1/1.gif",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/1/1.5.gif",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/1/2.gif",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/1/3.gif",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/1/4.gif"
              },
              "static": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/1/1.png",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/1/1.5.png",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/1/2.png",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/1/3.png",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/1/4.png"
              }
            },
            "light": {
              "animated": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/1/1.gif",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/1/1.5.gif",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/1/2.gif",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/1/3.gif",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/1/4.gif"
              },
              "static": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/1/1.png",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/1/1.5.png",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/1/2.png",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/1/3.png",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/1/4.png"
              }
            }
          },
          "can_cheer": true,
          "show_in_bits_card": true
        },
        {
          "min_bits": 100,
          "id": "100",
          "color": "#9c3ee8",
          "images": {
            "dark": {
              "animated": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/100/1.gif",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/100/1.5.gif",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/100/2.gif",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/100/3.gif",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/100/4.gif"
              },
              "static": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/100/1.png",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/100/1.5.png",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/100/2.png",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/100/3.png",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/100/4.png"
              }
            },
            "light": {
              "animated": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/100/1.gif",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/100/1.5.gif",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/100/2.gif",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/100/3.gif",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/100/4.gif"
              },
              "static": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/100/1.png",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/100/1.5.png",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/100/2.png",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/100/3.png",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/100/4.png"
              }
            }
          },
          "can_cheer": true,
          "show_in_bits_card": true
        },
        {
          "min_bits": 1000,
          "id": "1000",
          "color": "#1db2a5",
          "images": {
            "dark": {
              "animated": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/1000/1.gif",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/1000/1.5.gif",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/1000/2.gif",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/1000/3.gif",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/animated/1000/4.gif"
              },
              "static": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/1000/1.png",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/1000/1.5.png",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/1000/2.png",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/1000/3.png",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/dark/static/1000/4.png"
              }
            },
            "light": {
              "animated": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/1000/1.gif",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/1000/1.5.gif",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/1000/2.gif",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/1000/3.gif",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/animated/1000/4.gif"
              },
              "static": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/1000/1.png",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/1000/1.5.png",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/1000/2.png",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/1000/3.png",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/actions/cheer/light/static/1000/4.png"
              }
            }
          },
          "can_cheer": true,
          "show_in_bits_card": true
        }
      ],
      "type": "global_first_party",
      "order": 1,
      "last_updated": "2025-12-01T10:30:00Z",
      "is_charitable": false
    },
    {
      "prefix": "StreamlabsCharity",
      "tiers": [
        {
          "min_bits": 1,
          "id": "1",
          "color": "#1db2a5",
          "images": {
            "dark": {
              "animated": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/dark/animated/1/1.gif",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/dark/animated/1/1.5.gif",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/dark/animated/1/2.gif",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/dark/animated/1/3.gif",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/dark/animated/1/4.gif"
              },
              "static": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/dark/static/1/1.png",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/dark/static/1/1.5.png",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/dark/static/1/2.png",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/dark/static/1/3.png",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/dark/static/1/4.png"
              }
            },
            "light": {
              "animated": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/light/animated/1/1.gif",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/light/animated/1/1.5.gif",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/light/animated/1/2.gif",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/light/animated/1/3.gif",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/light/animated/1/4.gif"
              },
              "static": {
                "1": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/light/static/1/1.png",
                "1.5": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/light/static/1/1.5.png",
                "2": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/light/static/1/2.png",
                "3": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/light/static/1/3.png",
                "4": "https://d3aqoihi2n8ty8.cloudfront.net/partner-actions/streamlabs-charity/light/static/1/4.png"
              }
            }
          },
          "can_cheer": true,
          "show_in_bits_card": true
        }
      ],
      "type": "channel_custom",
      "order": 2,
      "last_updated": "2025-11-15T14:22:00Z",
      "is_charitable": true
    }
  ]
}
```

## GetCustomPowerUp

Get a broadcaster's Custom Power-ups.

**Requires:** a user access token with the `bits:read` or `channel:manage:power_ups` scope, or an app access token where the broadcaster has granted the app either scope

```go
resp, err := client.GetCustomPowerUp(ctx, &helix.GetCustomPowerUpParams{
    BroadcasterID: "274637212",
    // Optional: filter to specific Power-up IDs (max 50)
    IDs: []string{"92af127c-7326-4483-a52b-b0da0be61c02"},
    // Optional: only Power-ups this app (Client-Id) can update or delete
    OnlyManageableRewards: true,
})
if err != nil {
    // handle error
}

for _, pu := range resp.Data {
    fmt.Printf("%s — %d bits (enabled: %t)\n", pu.Title, pu.Bits, pu.IsEnabled)
}
```

**Parameters:**
- `BroadcasterID` (string, required): The broadcaster whose Custom Power-ups to get. Must match the user ID in a user access token.
- `IDs` ([]string, optional): Filter by Power-up IDs (max 50). If none are found, Twitch returns 404.
- `OnlyManageableRewards` (bool, optional): Return only the Custom Power-ups the calling app may manage. Default `false`.

**Sample Response:**
```json
{
  "data": [
    {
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
      "max_per_stream_setting": { "is_enabled": false, "max_per_stream": 0 },
      "max_per_user_per_stream_setting": { "is_enabled": false, "max_per_user_per_stream": 0 },
      "global_cooldown_setting": { "is_enabled": false, "global_cooldown_seconds": 0 },
      "is_paused": false,
      "is_in_stock": true,
      "default_image": {
        "url_1x": "https://static-cdn.jtvnw.net/.../28x28.png",
        "url_2x": "https://static-cdn.jtvnw.net/.../56x56.png",
        "url_4x": "https://static-cdn.jtvnw.net/.../112x112.png"
      },
      "redemptions_redeemed_current_stream": null,
      "cooldown_expires_at": null
    }
  ]
}
```

## CreateCustomPowerUp

Create a Custom Power-up in the broadcaster's channel. **Open beta.**

**Requires:** a user access token with the `channel:manage:power_ups` scope, or an app access token where the broadcaster has granted the app that scope

```go
pu, err := client.CreateCustomPowerUp(ctx, &helix.CreateCustomPowerUpParams{
    BroadcasterID: "141981764",
    Title:         "Alert the Horde",
    Bits:          100,
})
if err != nil {
    // handle error (e.g. *helix.APIError with StatusCode 400 for out-of-range values)
}
fmt.Printf("created %s (%s)\n", pu.Title, pu.ID)
```

**Parameters:**
- `BroadcasterID` (string, required): Must match the user ID in a user access token.
- `Title` (string, required): 1-45 characters, unique (case-insensitive) in the channel.
- `Bits` (int, required): 10-10,000.
- `Prompt` (string, optional): Shown when `IsUserInputRequired` is true. Max 200 characters.
- `IsEnabled` (*bool, optional): Default `true`.
- `BackgroundColor` (string, optional): Hex, e.g. `#9147FF`. Random if empty.
- `IsUserInputRequired` (*bool, optional): Default `false`.
- `IsMaxPerStreamEnabled` / `MaxPerStream` (*bool / *int, optional): Per-stream limit, min 1.
- `IsMaxPerUserPerStreamEnabled` / `MaxPerUserPerStream` (*bool / *int, optional): Per-user-per-stream limit, min 1.
- `IsGlobalCooldownEnabled` / `GlobalCooldownSeconds` (*bool / *int, optional): Cooldown, 1-604,800 seconds (7 days).

Returns the created `*CustomPowerUp`.

### Limitations

- Custom Power-ups are only available on monetized channels; others get 403 Forbidden.
- A channel may have at most 50 Custom Power-ups, enabled and disabled.
- **Only the app that created a Custom Power-up can update or delete it.** Other apps get 403 Forbidden. Use `OnlyManageableRewards` on `GetCustomPowerUp` to list the ones your app owns.
- Create, update and delete have per-client rate limits (429 Too Many Requests).
- The client does not validate values before sending; Twitch returns 400 Bad Request (as `*helix.APIError`) for out-of-range values or when AutoMod rejects the title or prompt. The limits are exported for your own validation:

| Constant | Value |
|----------|-------|
| `helix.MaxCustomPowerUpsPerChannel` | 50 |
| `helix.MaxCustomPowerUpTitleLength` | 45 |
| `helix.MaxCustomPowerUpPromptLength` | 200 |
| `helix.MinCustomPowerUpBits` | 10 |
| `helix.MaxCustomPowerUpBits` | 10000 |
| `helix.MaxCustomPowerUpGlobalCooldownSeconds` | 604800 |

## UpdateCustomPowerUp

Update a Custom Power-up. Only fields you set are sent, so only those change. **Open beta.**

**Requires:** a user access token with the `channel:manage:power_ups` scope, or an app access token where the broadcaster has granted the app that scope. Only the app that created the Power-up may update it.

```go
paused, bits := true, 250
pu, err := client.UpdateCustomPowerUp(ctx, &helix.UpdateCustomPowerUpParams{
    BroadcasterID: "141981764",
    ID:            "92af127c-7326-4483-a52b-b0da0be61c02",
    IsPaused:      &paused,
    Bits:          &bits,
})
```

**Parameters:** `BroadcasterID` and `ID` (required), plus any of the `CreateCustomPowerUp` fields and `IsPaused`. `Prompt` is a `*string` so it can be cleared by setting it to a pointer to `""`. Enabling a limit or cooldown also requires its value (`MaxPerStream`, `MaxPerUserPerStream`, `GlobalCooldownSeconds`).

Returns the updated `*CustomPowerUp`.

## DeleteCustomPowerUp

Delete a Custom Power-up, removing it from the channel if it is available. **Open beta.**

**Requires:** a user access token with the `channel:manage:power_ups` scope, or an app access token where the broadcaster has granted the app that scope. Only the app that created the Power-up may delete it.

```go
err := client.DeleteCustomPowerUp(ctx, "141981764", "92af127c-7326-4483-a52b-b0da0be61c02")
```

Returns no body (204 No Content). Twitch returns 404 if the Power-up doesn't exist.
