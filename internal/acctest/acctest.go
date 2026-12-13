package acctest

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/provider"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

const (
	ProviderName = "opnsense"
)

var (
	ProtoV6ProviderFactories map[string]func() (tfprotov6.ProviderServer, error) = protoV6ProviderFactoriesInit(context.Background(), ProviderName)
)

func protoV6ProviderFactoriesInit(ctx context.Context, providerNames ...string) map[string]func() (tfprotov6.ProviderServer, error) {
	factories := make(map[string]func() (tfprotov6.ProviderServer, error))

	for _, name := range providerNames {
		if name == ProviderName {
			serverFactory, _, err := provider.ProtoV6ProviderServerFactory(ctx)
			if err != nil {
				log.Fatal(err)
			}
			factories[name] = func() (tfprotov6.ProviderServer, error) {
				return serverFactory(), nil
			}
		}
	}

	return factories
}

func AccPreCheck(t *testing.T) {
	if v := os.Getenv("OPNSENSE_URI"); v == "" {
		t.Fatal("OPNSENSE_URI must be set for acceptance tests")
	}
	if v := os.Getenv("OPNSENSE_API_KEY"); v == "" {
		t.Fatal("OPNSENSE_API_KEY must be set for acceptance tests")
	}
	if v := os.Getenv("OPNSENSE_API_SECRET"); v == "" {
		t.Fatal("OPNSENSE_API_SECRET must be set for acceptance tests")
	}
}

// DomainOverridePreCheck skips the test unless OPNSENSE_TEST_DOMAIN_OVERRIDE=1.
// The addDomainOverride endpoint was removed in OPNsense 25+ and returns an empty
// body on newer versions. Set this variable only on OPNsense 24.x or earlier.
func DomainOverridePreCheck(t *testing.T) {
	t.Helper()
	AccPreCheck(t)
	if os.Getenv("OPNSENSE_TEST_DOMAIN_OVERRIDE") != "1" {
		t.Skip("OPNSENSE_TEST_DOMAIN_OVERRIDE=1 required: addDomainOverride endpoint removed in OPNsense 25+")
	}
}

// KeaDhcpv6PreCheck skips the test unless OPNSENSE_KEA_DHCPV6_IFACE is set to a
// valid interface name (e.g. "wan"). When set, it configures that interface in the
// Kea DHCPv6 general settings before the test runs and resets it to empty on cleanup.
func KeaDhcpv6PreCheck(t *testing.T) {
	t.Helper()
	AccPreCheck(t)

	iface := os.Getenv("OPNSENSE_KEA_DHCPV6_IFACE")
	if iface == "" {
		t.Skip("OPNSENSE_KEA_DHCPV6_IFACE must be set to a valid interface (e.g. 'wan') for Kea DHCPv6 tests")
	}

	uri := os.Getenv("OPNSENSE_URI")
	key := os.Getenv("OPNSENSE_API_KEY")
	secret := os.Getenv("OPNSENSE_API_SECRET")

	if err := setKeaDhcpv6Interface(t, uri, key, secret, iface); err != nil {
		t.Fatalf("KeaDhcpv6PreCheck: failed to configure interface %q: %s", iface, err)
	}

	t.Cleanup(func() {
		if err := setKeaDhcpv6Interface(t, uri, key, secret, ""); err != nil {
			t.Logf("KeaDhcpv6PreCheck cleanup: failed to reset interface: %s", err)
		}
	})
}

func setKeaDhcpv6Interface(t *testing.T, uri, key, secret, iface string) error {
	t.Helper()

	body, err := json.Marshal(map[string]any{
		"dhcpv6": map[string]any{
			"general": map[string]any{
				"interfaces": iface,
			},
		},
	})
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, uri+"/api/kea/dhcpv6/set", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(key+":"+secret)))

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true",
		},
	}
	client := &http.Client{Transport: tr}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var result struct {
		Result string `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	if result.Result != "saved" {
		return fmt.Errorf("unexpected result: %q", result.Result)
	}
	return nil
}

// endpointAvailable reports whether a GET on the given API path returns 200.
// OPNsense answers 404 for controllers that are not installed.
func endpointAvailable(t *testing.T, apiPath string) bool {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, os.Getenv("OPNSENSE_URI")+apiPath, nil)
	if err != nil {
		t.Fatalf("new request: %s", err)
	}
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString(
		[]byte(os.Getenv("OPNSENSE_API_KEY")+":"+os.Getenv("OPNSENSE_API_SECRET"))))

	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true",
		},
	}}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("probe %s: %s", apiPath, err)
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

// BindPreCheck skips the test when the os-bind plugin is not installed.
func BindPreCheck(t *testing.T) {
	t.Helper()
	AccPreCheck(t)
	if !endpointAvailable(t, "/api/bind/general/get") {
		t.Skip("os-bind plugin not installed (GET /api/bind/general/get did not return 200)")
	}
}

// DyndnsPreCheck skips the test when the os-ddclient plugin is not installed.
func DyndnsPreCheck(t *testing.T) {
	t.Helper()
	AccPreCheck(t)
	if !endpointAvailable(t, "/api/dyndns/settings/get") {
		t.Skip("os-ddclient plugin not installed (GET /api/dyndns/settings/get did not return 200)")
	}
}

// KeaDdnsPreCheck skips the test when the OPNsense version has no Kea DDNS
// support (KeaDdns model, /api/kea/ddns/*).
func KeaDdnsPreCheck(t *testing.T) {
	t.Helper()
	AccPreCheck(t)
	if !endpointAvailable(t, "/api/kea/ddns/get") {
		t.Skip("Kea DDNS not supported by this OPNsense version (GET /api/kea/ddns/get did not return 200)")
	}
}

// NodeExporterPreCheck skips the test when the os-node_exporter plugin is not
// installed.
func NodeExporterPreCheck(t *testing.T) {
	t.Helper()
	AccPreCheck(t)
	if !endpointAvailable(t, "/api/nodeexporter/general/get") {
		t.Skip("os-node_exporter plugin not installed (GET /api/nodeexporter/general/get did not return 200)")
	}
}

// MdnsRepeaterPreCheck skips the test when the os-mdns-repeater plugin is not
// installed.
func MdnsRepeaterPreCheck(t *testing.T) {
	t.Helper()
	AccPreCheck(t)
	if !endpointAvailable(t, "/api/mdnsrepeater/settings/get") {
		t.Skip("os-mdns-repeater plugin not installed (GET /api/mdnsrepeater/settings/get did not return 200)")
	}
}

// RadvdPreCheck skips the test when the OPNsense version has no Router
// Advertisements API (/api/radvd/*).
func RadvdPreCheck(t *testing.T) {
	t.Helper()
	AccPreCheck(t)
	if !endpointAvailable(t, "/api/radvd/settings/search_entry") {
		t.Skip("Router Advertisements API not supported by this OPNsense version (GET /api/radvd/settings/search_entry did not return 200)")
	}
}

// DnsmasqPreCheck runs Dnsmasq for the duration of the test. On 26.7 every
// Dnsmasq reconfigure fails while the service is disabled (stopping a service
// that is not running answers "Error (1)"), so the host, tag, range and option
// resources need it running. DNS uses port 53053 so Unbound keeps port 53, and
// DHCP is off on wan so test ranges never serve the VM's network. The cleanup
// disables Dnsmasq again.
func DnsmasqPreCheck(t *testing.T) {
	t.Helper()
	AccPreCheck(t)

	if err := setDnsmasqSettings(map[string]any{
		"enable": "1", "port": "53053", "dhcp": map[string]any{"no_interface": "wan"},
	}); err != nil {
		t.Fatalf("DnsmasqPreCheck: failed to enable dnsmasq: %s", err)
	}

	t.Cleanup(func() {
		if err := setDnsmasqSettings(map[string]any{
			"enable": "0", "port": "", "dhcp": map[string]any{"no_interface": ""},
		}); err != nil {
			t.Logf("DnsmasqPreCheck cleanup: failed to disable dnsmasq: %s", err)
		}
	})
}

// setDnsmasqSettings saves the given general settings and reconfigures Dnsmasq.
func setDnsmasqSettings(settings map[string]any) error {
	var saved struct {
		Result string `json:"result"`
	}
	if err := postJSON("/api/dnsmasq/settings/set", map[string]any{"dnsmasq": settings}, &saved); err != nil {
		return err
	}
	if saved.Result != "saved" {
		return fmt.Errorf("unexpected result: %q", saved.Result)
	}

	var reconfigured struct {
		Status string `json:"status"`
	}
	if err := postJSON("/api/dnsmasq/service/reconfigure", map[string]any{}, &reconfigured); err != nil {
		return err
	}
	if reconfigured.Status != "ok" {
		return fmt.Errorf("reconfigure: unexpected status: %q", reconfigured.Status)
	}
	return nil
}

// postJSON POSTs body to the given API path and decodes the response into out.
func postJSON(apiPath string, body any, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, os.Getenv("OPNSENSE_URI")+apiPath, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString(
		[]byte(os.Getenv("OPNSENSE_API_KEY")+":"+os.Getenv("OPNSENSE_API_SECRET"))))

	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: os.Getenv("OPNSENSE_ALLOW_INSECURE") == "true",
		},
	}}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", apiPath, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: unexpected status: %d", apiPath, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("%s: decode response: %w", apiPath, err)
	}
	return nil
}
