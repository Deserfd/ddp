package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/Deserfd/ddp/internal/honeytoken"
	"github.com/Deserfd/ddp/internal/model"
	"github.com/Deserfd/ddp/internal/service"
)

type App struct {
	svc    *service.Service
	stdout io.Writer
	stderr io.Writer
}

func New(svc *service.Service, stdout, stderr io.Writer) *App {
	return &App{svc: svc, stdout: stdout, stderr: stderr}
}

func (a *App) Run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return a.usageError()
	}

	switch args[0] {
	case "place":
		return a.runPlace(ctx, args[1:])
	case "check":
		return a.runCheck(ctx, args[1:])
	case "list":
		return a.runList(ctx, args[1:])
	default:
		return fmt.Errorf("unknown command %q\n\n%s", args[0], usageText())
	}
}

func (a *App) runPlace(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("place", flag.ContinueOnError)
	fs.SetOutput(a.stderr)

	var req honeytoken.PlaceRequest
	fs.StringVar(&req.Type, "type", "", "Honeytoken type: file or credential")
	fs.StringVar(&req.Path, "path", "", "Path for a file honeytoken")
	fs.StringVar(&req.Content, "content", "", "File content")
	fs.StringVar(&req.Target, "target", "", "Credential target: registry or browser")
	fs.StringVar(&req.Name, "name", "", "Registry credential name")
	fs.StringVar(&req.Password, "password", "", "Registry credential password")
	fs.StringVar(&req.URL, "url", "", "Browser credential URL")
	fs.StringVar(&req.Login, "login", "", "Browser credential login")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if err := validatePlaceRequest(req); err != nil {
		return err
	}

	token, err := a.svc.Place(ctx, req)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(a.stdout, "Placed honeytoken #%d (%s/%s) at %s\n", token.ID, token.Type, emptyDash(token.Target), token.Path)
	return err
}

func (a *App) runCheck(ctx context.Context, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("command check does not accept positional arguments")
	}

	results, err := a.svc.Check(ctx)
	if err != nil {
		return err
	}

	var failures []string
	triggered := 0

	for _, result := range results {
		if result.Changed {
			triggered++
			if _, writeErr := fmt.Fprintf(a.stdout, "Token #%d triggered: %s (%s)\n", result.Token.ID, result.Action, result.Token.Status); writeErr != nil {
				failures = append(failures, writeErr.Error())
			}
		}

		if result.Err != nil {
			failures = append(failures, fmt.Sprintf("token #%d: %v", result.Token.ID, result.Err))
		}
	}

	if _, writeErr := fmt.Fprintf(a.stdout, "Checked %d honeytokens, triggered %d\n", len(results), triggered); writeErr != nil {
		failures = append(failures, writeErr.Error())
	}

	if len(failures) > 0 {
		return errors.New(strings.Join(failures, "\n"))
	}

	return nil
}

func (a *App) runList(ctx context.Context, args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("command list does not accept positional arguments")
	}

	tokens, err := a.svc.List(ctx)
	if err != nil {
		return err
	}

	writer := tabwriter.NewWriter(a.stdout, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(writer, "ID\tTYPE\tTARGET\tNAME\tPATH\tSTATUS\tUPDATED_AT"); err != nil {
		return err
	}

	for _, token := range tokens {
		if _, err := fmt.Fprintf(
			writer,
			"%d\t%s\t%s\t%s\t%s\t%s\t%s\n",
			token.ID,
			token.Type,
			emptyDash(token.Target),
			emptyDash(token.Name),
			token.Path,
			token.Status,
			token.UpdatedAt.Format(time.RFC3339),
		); err != nil {
			return err
		}
	}

	return writer.Flush()
}

func validatePlaceRequest(req honeytoken.PlaceRequest) error {
	switch req.Type {
	case model.TokenTypeFile:
		if req.Path == "" {
			return fmt.Errorf("flag --path is required for type=file")
		}
		return nil
	case model.TokenTypeCredential:
		switch req.Target {
		case model.TargetRegistry:
			if req.Name == "" {
				return fmt.Errorf("flag --name is required for credential target=registry")
			}
			if req.Password == "" {
				return fmt.Errorf("flag --password is required for credential target=registry")
			}
			return nil
		case model.TargetBrowser:
			if req.URL == "" {
				return fmt.Errorf("flag --url is required for credential target=browser")
			}
			if req.Login == "" {
				return fmt.Errorf("flag --login is required for credential target=browser")
			}
			return nil
		default:
			return fmt.Errorf("flag --target must be registry or browser when --type=credential")
		}
	default:
		return fmt.Errorf("flag --type must be file or credential")
	}
}

func usageText() string {
	return `Usage:
  agent place --type=file --path=/tmp/secret.txt --content="password=supersecret123"
  agent place --type=credential --target=registry --name=HoneyUser --password=fakePass
  agent place --type=credential --target=browser --url=example.com --login=honey
  agent check
  agent list`
}

func (a *App) usageError() error {
	_, _ = fmt.Fprintln(a.stderr, usageText())
	return fmt.Errorf("command is required")
}

func emptyDash(value string) string {
	if value == "" {
		return "-"
	}

	return value
}
