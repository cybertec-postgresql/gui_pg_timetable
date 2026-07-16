// Package alerts watches pg_timetable installations for new failures and
// dispatches notifications (an in-app feed plus webhook/Slack channels).
package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"syscall"
	"time"

	"github.com/cybertec-postgresql/pg_timetable-studio/internal/control"
	"github.com/cybertec-postgresql/pg_timetable-studio/internal/timetable"
)

// Poller periodically scans each enabled installation's execution_log for new
// non-ignored failures and fires alerts.
type Poller struct {
	store    *control.Store
	clients  *timetable.Clients
	hc       *http.Client
	interval time.Duration
}

// New builds a poller. Start it with Run in a goroutine.
func New(store *control.Store, clients *timetable.Clients) *Poller {
	return &Poller{
		store:    store,
		clients:  clients,
		hc:       safeClient(10 * time.Second),
		interval: 30 * time.Second,
	}
}

// Run polls until ctx is cancelled.
func (p *Poller) Run(ctx context.Context) {
	log.Printf("alerting: poller started (interval %s)", p.interval)
	t := time.NewTicker(p.interval)
	defer t.Stop()
	p.tick(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			p.tick(ctx)
		}
	}
}

func (p *Poller) tick(ctx context.Context) {
	insts, err := p.store.ListInstallations(ctx)
	if err != nil {
		return
	}
	channels, _ := p.store.EnabledAlertChannels(ctx)
	for _, inst := range insts {
		if !inst.Enabled {
			continue
		}
		p.checkInstallation(ctx, inst, channels)
	}
}

func (p *Poller) checkInstallation(ctx context.Context, inst control.Installation, channels []control.AlertChannel) {
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	pool, err := p.clients.Pool(cctx, inst.ID)
	if err != nil {
		return // unreachable this tick; try again next time
	}
	wm, ok, err := p.store.AlertWatermark(cctx, inst.ID)
	if err != nil {
		return
	}
	if !ok {
		// First time we see this installation: start watching from now so we
		// don't alert on the whole backlog of historical failures.
		_ = p.store.SetAlertWatermark(cctx, inst.ID, time.Now())
		return
	}

	fails, err := timetable.FailuresSince(cctx, pool, inst.SchemaName, wm, 200)
	if err != nil {
		return
	}
	maxTs := wm
	for _, f := range fails {
		if f.LastRun.After(maxTs) {
			maxTs = f.LastRun
		}
		msg := message(inst, f)
		delivered := p.dispatch(cctx, channels, inst, f, msg)
		txid := f.Txid
		_ = p.store.InsertAlert(cctx, control.Alert{
			InstallationID: inst.ID,
			ChainID:        f.ChainID,
			ChainName:      f.ChainName,
			TaskName:       f.TaskName,
			Txid:           &txid,
			ReturnCode:     f.ReturnCode,
			OccurredAt:     f.LastRun,
			Message:        msg,
			Delivered:      delivered,
		})
	}
	if maxTs.After(wm) {
		_ = p.store.SetAlertWatermark(cctx, inst.ID, maxTs)
	}
}

func (p *Poller) dispatch(ctx context.Context, channels []control.AlertChannel, inst control.Installation, f timetable.Failure, msg string) bool {
	if len(channels) == 0 {
		return false
	}
	data := map[string]any{
		"installation": inst.Name,
		"chain":        strOr(f.ChainName, ""),
		"task":         strOr(f.TaskName, ""),
		"txid":         f.Txid,
		"return_code":  f.ReturnCode,
		"message":      msg,
		"occurred_at":  f.LastRun.UTC().Format(time.RFC3339),
	}
	any := false
	for _, ch := range channels {
		if err := deliver(ctx, p.hc, ch, payloadFor(ch, msg, data)); err == nil {
			any = true
		}
	}
	return any
}

func message(inst control.Installation, f timetable.Failure) string {
	rc := -1
	if f.ReturnCode != nil {
		rc = *f.ReturnCode
	}
	return fmt.Sprintf("[%s] chain %q step %q failed (rc %d)", inst.Name, strOr(f.ChainName, "?"), strOr(f.TaskName, "?"), rc)
}

func strOr(p *string, d string) string {
	if p != nil && *p != "" {
		return *p
	}
	return d
}

func payloadFor(ch control.AlertChannel, msg string, data map[string]any) []byte {
	if ch.Kind == "slack" {
		b, _ := json.Marshal(map[string]string{"text": msg})
		return b
	}
	b, _ := json.Marshal(data)
	return b
}

func deliver(ctx context.Context, hc *http.Client, ch control.AlertChannel, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ch.Target, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 4096))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("channel returned HTTP %d", res.StatusCode)
	}
	return nil
}

// TestChannel posts a sample notification to a channel and reports the result.
func TestChannel(ctx context.Context, ch control.AlertChannel) error {
	msg := "pg_timetable Studio — test notification ✅"
	data := map[string]any{"message": msg, "test": true, "occurred_at": time.Now().UTC().Format(time.RFC3339)}
	return deliver(ctx, safeClient(10*time.Second), ch, payloadFor(ch, msg, data))
}

// safeControl blocks outbound webhook connections to link-local addresses — in
// particular the cloud metadata endpoint 169.254.169.254 — and to the
// unspecified address. This is applied at dial time (so it can't be bypassed by
// DNS rebinding) to stop an admin-configured webhook URL from being used to
// reach cloud credentials. Loopback and private ranges stay reachable on
// purpose: internal webhooks are a legitimate use case for a self-hosted tool.
func safeControl(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("cannot resolve webhook host %q", host)
	}
	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return fmt.Errorf("webhook target %s is not allowed", ip)
	}
	return nil
}

func safeClient(timeout time.Duration) *http.Client {
	d := &net.Dialer{Timeout: 5 * time.Second, Control: safeControl}
	return &http.Client{
		Timeout:   timeout,
		Transport: &http.Transport{DialContext: d.DialContext, TLSHandshakeTimeout: 5 * time.Second},
	}
}
