package toclientlib

/*
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Blockcast/trafficops-client/go-tc"
)

// transport notes in events when the client drops its idle connections.
type transport struct {
	http.RoundTripper
	events *[]string
}

func (t transport) CloseIdleConnections() { *t.events = append(*t.events, "close") }

// Traffic Ops answers 401 to an expired session and 403 to a known user who may not do
// this. Only the first is worth a new login, and only once. The login closes the idle
// connections first, so that it presents the client certificate of today.
func TestReqLogsInAgainOnceAndOnlyOn401(t *testing.T) {
	for _, tt := range []struct {
		name     string
		answers  []int // to the PUT, in order; the last one repeats
		login    int
		want     string
		wantCode int
	}{
		{"accepted", []int{200}, 200, "PUT", 200},
		{"refused", []int{403}, 200, "PUT", 403},
		{"expired session", []int{401, 200}, 200, "PUT close login PUT", 200},
		{"expired session, then refused", []int{401, 403}, 200, "PUT close login PUT", 403},
		{"unauthorized even after the new login", []int{401}, 200, "PUT close login PUT", 401},
		{"the new login fails", []int{401}, 401, "PUT close login", 401},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var events []string
			puts := 0
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/user/login") {
					events = append(events, "login")
					w.WriteHeader(tt.login)
					if tt.login == http.StatusOK {
						fmt.Fprint(w, `{"alerts":[{"level":"success","text":"Successfully logged in."}]}`)
					} else {
						fmt.Fprint(w, `{"alerts":[{"level":"error","text":"Invalid username or password."}]}`)
					}
					return
				}
				events = append(events, r.Method)
				if body, _ := io.ReadAll(r.Body); string(body) != `"x"` {
					t.Errorf("request %d has the body %s", puts+1, body)
				}
				code := tt.answers[min(puts, len(tt.answers)-1)]
				puts++
				w.WriteHeader(code)
				if code == http.StatusOK {
					fmt.Fprint(w, `{"response":{}}`)
				} else {
					fmt.Fprintf(w, `{"alerts":[{"level":"error","text":"answer %d"}]}`, code)
				}
			}))
			defer ts.Close()

			to := NewClient("", "", ts.URL, "test", &http.Client{Transport: transport{http.DefaultTransport, &events}}, []string{"5.0"})
			var resp struct {
				tc.Alerts
			}
			inf, err := to.Req(http.MethodPut, "/servers/1", "x", nil, &resp)
			if got := strings.Join(events, " "); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if inf.StatusCode != tt.wantCode || (err == nil) != (tt.wantCode == http.StatusOK) {
				t.Errorf("got status %d and error %v, want status %d", inf.StatusCode, err, tt.wantCode)
			}
			// The caller must not find the 401's alert in the answer that followed it.
			if tt.wantCode == http.StatusOK && resp.HasAlerts() {
				t.Errorf("an accepted request carries the alerts %v", resp.Alerts)
			}
		})
	}
}
