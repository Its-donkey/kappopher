package helix

import (
	"encoding/json"
	"testing"
)

// Tests for the is_free_trial field added in Twitch's 2026-12-11 changelog (#117).

func TestIsFreeTrial_Unmarshal(t *testing.T) {
	cases := []struct {
		name    string
		payload string
		target  any
		get     func(any) bool
	}{
		{"Subscription", `{"user_id":"1","tier":"1000","is_free_trial":true}`, &Subscription{},
			func(v any) bool { return v.(*Subscription).IsFreeTrial }},
		{"UserSubscription", `{"broadcaster_id":"1","tier":"1000","is_free_trial":true}`, &UserSubscription{},
			func(v any) bool { return v.(*UserSubscription).IsFreeTrial }},
		{"ChannelSubscribeEvent", `{"user_id":"1","tier":"1000","is_gift":false,"is_free_trial":true}`, &ChannelSubscribeEvent{},
			func(v any) bool { return v.(*ChannelSubscribeEvent).IsFreeTrial }},
		{"ChannelSubscriptionEndEvent", `{"user_id":"1","tier":"1000","is_gift":false,"is_free_trial":true}`, &ChannelSubscriptionEndEvent{},
			func(v any) bool { return v.(*ChannelSubscriptionEndEvent).IsFreeTrial }},
		{"ChatNotificationSub", `{"sub_tier":"1000","is_prime":false,"duration_months":1,"is_free_trial":true}`, &ChatNotificationSub{},
			func(v any) bool { return v.(*ChatNotificationSub).IsFreeTrial }},
		{"ChatNotificationResub", `{"cumulative_months":1,"sub_plan":"1000","is_gift":false,"is_free_trial":true}`, &ChatNotificationResub{},
			func(v any) bool { return v.(*ChatNotificationResub).IsFreeTrial }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := json.Unmarshal([]byte(tc.payload), tc.target); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if !tc.get(tc.target) {
				t.Errorf("expected IsFreeTrial=true")
			}
		})
	}
}

func TestChatNotificationResub_FreeTrialKeepsSubPlan(t *testing.T) {
	var r ChatNotificationResub
	if err := json.Unmarshal([]byte(`{"sub_plan":"2000","is_free_trial":true}`), &r); err != nil {
		t.Fatal(err)
	}
	if r.SubTier != "2000" || !r.IsFreeTrial {
		t.Errorf("got SubTier=%q IsFreeTrial=%v", r.SubTier, r.IsFreeTrial)
	}
}

func TestIsFreeTrial_DefaultsFalse(t *testing.T) {
	var s Subscription
	if err := json.Unmarshal([]byte(`{"user_id":"1","tier":"1000"}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.IsFreeTrial {
		t.Error("expected IsFreeTrial=false when field absent")
	}
}

func TestIRCUserNotice_FreeTrialMsgParam(t *testing.T) {
	raw := "@badge-info=;badges=;color=;display-name=Viewer;emotes=;flags=;id=abc;login=viewer;mod=0;msg-id=sub;msg-param-cumulative-months=1;msg-param-is-free-trial=true;msg-param-sub-plan=1000;room-id=1;subscriber=1;system-msg=;tmi-sent-ts=1;user-id=2;user-type= :tmi.twitch.tv USERNOTICE #channel"
	msg := parseIRCMessage(raw)
	n := parseUserNotice(msg)
	if n.MsgParams["is-free-trial"] != "true" {
		t.Errorf("expected is-free-trial=true, got %q", n.MsgParams["is-free-trial"])
	}
}
