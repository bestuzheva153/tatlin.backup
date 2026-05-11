package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const defaultServerURL = "http://127.0.0.1:8080"

type apiResponse struct {
	Servers []string `json:"servers"`
	Error   string   `json:"error"`
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet("dnsctl", flag.ContinueOnError)
	flags.SetOutput(os.Stdout)
	serverURL := flags.String("server", defaultServerURL, "DNS server API URL")
	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: dnsctl [--server URL] <command> [arguments]\n\n")
		fmt.Fprintln(flags.Output(), "Commands:")
		fmt.Fprintln(flags.Output(), "  list                 Show all DNS servers")
		fmt.Fprintln(flags.Output(), "  add <ip>             Add DNS server")
		fmt.Fprintln(flags.Output(), "  delete <ip>          Delete DNS server")
		fmt.Fprintln(flags.Output(), "  help                 Show this help")
		fmt.Fprintln(flags.Output(), "\nOptions:")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	rest := flags.Args()
	if len(rest) == 0 || rest[0] == "help" {
		flags.Usage()
		return nil
	}

	client := &Client{
		baseURL: strings.TrimRight(*serverURL, "/"),
		http:    &http.Client{Timeout: 10 * time.Second},
	}

	switch rest[0] {
	case "list":
		if len(rest) != 1 {
			return fmt.Errorf("list does not accept arguments")
		}
		servers, err := client.List()
		if err != nil {
			return err
		}
		for _, server := range servers {
			fmt.Println(server)
		}
		return nil
	case "add":
		if len(rest) != 2 {
			return fmt.Errorf("usage: dnsctl add <ip>")
		}
		return client.Add(rest[1])
	case "delete", "remove", "rm":
		if len(rest) != 2 {
			return fmt.Errorf("usage: dnsctl delete <ip>")
		}
		return client.Delete(rest[1])
	default:
		return fmt.Errorf("unknown command %q", rest[0])
	}
}

type Client struct {
	baseURL string
	http    *http.Client
}

func (c *Client) List() ([]string, error) {
	var response apiResponse
	if err := c.do(http.MethodGet, "/dns", nil, &response); err != nil {
		return nil, err
	}
	return response.Servers, nil
}

func (c *Client) Add(address string) error {
	return c.do(http.MethodPost, "/dns", map[string]string{"address": address}, nil)
}

func (c *Client) Delete(address string) error {
	return c.do(http.MethodDelete, "/dns", map[string]string{"address": address}, nil)
}

func (c *Client) do(method, path string, payload any, out *apiResponse) error {
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}

	request, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	var apiResp apiResponse
	if err := json.NewDecoder(response.Body).Decode(&apiResp); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("decode server response: %w", err)
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		if apiResp.Error != "" {
			return errors.New(apiResp.Error)
		}
		return fmt.Errorf("server returned status %s", response.Status)
	}

	if out != nil {
		*out = apiResp
	}
	return nil
}
