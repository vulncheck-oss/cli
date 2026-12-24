package inquiry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode"

	"github.com/vulncheck-oss/cli/pkg/environment"
	"github.com/vulncheck-oss/cli/pkg/sdk"
	"github.com/vulncheck-oss/cli/pkg/session"
)

type Inquiry struct {
	Hash       string
	Token      string
	Name       string
	IP         string
	Agent      string
	Location   string
	Coordinate string
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

type Response struct {
	Benchmark float64 `json:"_benchmark"`
	Message   string  `json:"message"`
	Data      Inquiry `json:"data"`
}

// Port is the loopback port the console posts the login callback to.
var Port = "8678"

// loopbackHosts are the only addresses the login listener binds. The console
// posts to [::1]; 127.0.0.1 covers machines and dev setups that use IPv4.
var loopbackHosts = []string{"127.0.0.1", "::1"}

// maxCallbackBody caps the callback body; it only ever carries a hash or token.
const maxCallbackBody = 4096

func ListenForHash() (string, error) {
	return ListenFor("inquiry", func(w http.ResponseWriter, r *http.Request, hash string) {
		if err := UpdateInquiry(hash); err != nil {
			fmt.Println(err)
		}
	})
}

func ListenForToken() (string, error) {
	return ListenFor("token", func(w http.ResponseWriter, r *http.Request, token string) {
	})
}

// HashResult is the callback body. The console sends the value as "hash",
// except for a denied request, which it sends as "token".
type HashResult struct {
	Hash  string `json:"hash"`
	Token string `json:"token"`
}

// allowedHost reports whether the Host header names the loopback listener,
// which stops a DNS-rebound page from reaching it under another name.
func allowedHost(host string) bool {
	h, p, err := net.SplitHostPort(host)
	if err != nil || p != Port {
		return false
	}
	return h == "localhost" || slices.Contains(loopbackHosts, h)
}

// callbackHandler accepts one callback from the console. It only takes a JSON
// POST from the console's own origin, so a page on another site can't plant a
// value: the content type forces a CORS preflight, and the preflight only
// allows the console.
func callbackHandler(path string, action func(http.ResponseWriter, *http.Request, string), deliver func(string)) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/"+path, func(w http.ResponseWriter, r *http.Request) {
		if !allowedHost(r.Host) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		origin := environment.Env.WEB
		if origin == "" || r.Header.Get("Origin") != origin {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Vary", "Origin")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
			return
		}

		if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
			http.Error(w, "Unsupported content type", http.StatusUnsupportedMediaType)
			return
		}

		var result HashResult
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCallbackBody)).Decode(&result); err != nil {
			http.Error(w, "Failed to decode request body", http.StatusBadRequest)
			return
		}

		value := result.Hash
		if value == "" {
			value = result.Token
		}
		if value == "" {
			http.Error(w, "Missing value", http.StatusBadRequest)
			return
		}

		action(w, r, value)
		w.WriteHeader(http.StatusOK)
		deliver(value)
	})
	return mux
}

// listenLoopback binds Port on each loopback address. An address the machine
// does not have (no IPv6 loopback, say) is skipped, but one that exists and is
// already taken is an error: the console posts to a single address, so
// carrying on with only the others would leave whoever holds that address to
// receive the login callback, token included.
func listenLoopback() ([]net.Listener, error) {
	var listeners []net.Listener
	var errs []error
	for _, h := range loopbackHosts {
		ln, err := net.Listen("tcp", net.JoinHostPort(h, Port))
		if err != nil {
			if !isAddrNotAvailable(err) {
				for _, open := range listeners {
					_ = open.Close()
				}
				return nil, err
			}
			errs = append(errs, err)
			continue
		}
		listeners = append(listeners, ln)
	}
	if len(listeners) == 0 {
		return nil, errors.Join(errs...)
	}
	return listeners, nil
}

func ListenFor(path string, action func(http.ResponseWriter, *http.Request, string)) (string, error) {
	values := make(chan string, 1)
	var once sync.Once
	deliver := func(v string) {
		once.Do(func() { values <- v })
	}

	listeners, err := listenLoopback()
	if err != nil {
		return "", err
	}

	server := &http.Server{
		Handler:           callbackHandler(path, action, deliver),
		ReadHeaderTimeout: 5 * time.Second,
	}
	for _, ln := range listeners {
		go func(ln net.Listener) {
			if err := server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				fmt.Println(err)
			}
		}(ln)
	}

	var value string
	select {
	case value = <-values:
	case <-time.After(30 * time.Second):
	}
	Shutdown(server)

	return value, nil
}

// ListenForLogin runs both callbacks of a web login, the inquiry hash and then
// the token, on one listener and returns the token. Holding the port from
// start to finish matters: releasing it between the two steps left a window in
// which another local process could bind it and be handed the token.
//
// Each step waits up to 30 seconds. As with ListenFor, running out of time is
// not an error; the token is returned empty.
func ListenForLogin() (string, error) {
	hashes := make(chan string, 1)
	tokens := make(chan string, 1)
	var hashOnce, tokenOnce sync.Once
	var tokenStep atomic.Bool

	listeners, err := listenLoopback()
	if err != nil {
		return "", err
	}

	mux := http.NewServeMux()
	mux.Handle("/inquiry", callbackHandler("inquiry",
		func(w http.ResponseWriter, r *http.Request, hash string) {
			if err := UpdateInquiry(hash); err != nil {
				fmt.Println(err)
			}
		},
		func(v string) {
			// Open the token step here, before the console sees this
			// response, so a token posted straight afterwards is not lost.
			tokenStep.Store(true)
			hashOnce.Do(func() { hashes <- v })
		}))
	mux.Handle("/token", callbackHandler("token",
		func(http.ResponseWriter, *http.Request, string) {},
		func(v string) {
			// Not before the inquiry step is over, as when the two steps
			// each had their own listener.
			if tokenStep.Load() {
				tokenOnce.Do(func() { tokens <- v })
			}
		}))

	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	for _, ln := range listeners {
		go func(ln net.Listener) {
			if err := server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				fmt.Println(err)
			}
		}(ln)
	}
	defer Shutdown(server)

	select {
	case <-hashes:
	case <-time.After(30 * time.Second):
	}
	tokenStep.Store(true)

	var token string
	select {
	case token = <-tokens:
	case <-time.After(30 * time.Second):
	}
	return token, nil
}

func Shutdown(server *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		fmt.Println(err)
	}
}

// UpdateInquiry update the inquiry passing ComputerName and user agent
func UpdateInquiry(hash string) error {
	var responseJSON *Response
	// The hash arrives over the loopback callback; keep it to one path
	// segment so it cannot steer this request to another route.
	segment, err := sdk.PathSegment("inquiry", hash)
	if err != nil {
		return err
	}
	response, err := session.Connect("").
		Form("name", GetName()).
		Request("PUT", "/inquiry/"+segment)

	if err != nil {
		return err
	}
	defer func() {
		if err := response.Body.Close(); err != nil {
			_ = err
		}
	}()
	_ = json.NewDecoder(response.Body).Decode(&responseJSON)
	return nil
}

// GetName returns the ComputerName and/or hostname of the machine
func GetName() string {

	var out []byte
	var err error

	if strings.HasPrefix(runtime.GOOS, "darwin") {
		out, err = exec.Command("scutil", "--get", "ComputerName").Output()
	} else {
		out, err = exec.Command("hostname").Output()
	}
	if err != nil {
		return ""
	}

	return filterASCII(strings.TrimSpace(string(out)))
}

// filterASCII removes non-ASCII characters from the input string
// and converts high ASCII apostrophes to standard ASCII apostrophes
func filterASCII(input string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\u2018', '\u2019', '\u201B', '\u0060', '\u00B4': // Left single quotation mark, right single quotation mark, single high-reversed-9 quotation mark, grave accent, acute accent
			return '\''
		case '\u201C', '\u201D', '\u201F': // Left double quotation mark, right double quotation mark, double high-reversed-9 quotation mark
			return '"'
		default:
			if r > unicode.MaxASCII {
				return -1
			}
			return r
		}
	}, input)
}

// IsPortAvailable reports whether port is free on every loopback address the
// login listener binds.
func IsPortAvailable(port string) bool {
	port = strings.TrimPrefix(port, ":")
	for _, h := range loopbackHosts {
		ln, err := net.Listen("tcp", net.JoinHostPort(h, port))
		if err != nil {
			if isAddrNotAvailable(err) {
				continue
			}
			return false
		}
		_ = ln.Close()
	}
	return true
}

// isAddrNotAvailable reports whether a listen failed because the address
// doesn't exist on this machine (e.g. no IPv6 loopback), not because it's taken.
func isAddrNotAvailable(err error) bool {
	return errors.Is(err, syscall.EADDRNOTAVAIL) || errors.Is(err, syscall.EAFNOSUPPORT)
}
