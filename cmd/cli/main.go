package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/jiyeol-lee/cli/internal/gcal"
	"github.com/jiyeol-lee/cli/internal/xdg"
	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	err := run(ctx, os.Args[1:], os.Stdout, newGoogleCalendar)
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "cli:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout io.Writer, newCalendar func(context.Context) (gcal.Calendar, error)) error {
	if len(args) == 0 {
		return fmt.Errorf("%s", gcal.Usage)
	}
	if args[0] != "gcal" {
		return fmt.Errorf("unknown app %q", args[0])
	}
	command, err := gcal.ParseCommand(args[1:])
	if err != nil {
		return err
	}
	if command.Help {
		_, err := fmt.Fprintln(stdout, gcal.Usage)
		return err
	}
	cal, err := newCalendar(ctx)
	if err != nil {
		return err
	}
	return (gcal.App{Calendar: cal, Stdout: stdout}).Run(ctx, command)
}

func newGoogleCalendar(ctx context.Context) (gcal.Calendar, error) {
	tokenPath, err := xdg.GoogleTokenPath()
	if err != nil {
		return gcal.Calendar{}, err
	}
	oauth := gcal.OAuth{TokenPath: tokenPath, Stdout: os.Stderr}
	client, err := oauth.Client(ctx)
	if err != nil {
		return gcal.Calendar{}, err
	}
	service, err := calendar.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return gcal.Calendar{}, fmt.Errorf("create Google Calendar client: %w", err)
	}
	return gcal.Calendar{Source: gcal.GoogleSource{Service: service}, CalendarID: os.Getenv("GCAL_CALENDAR_ID")}, nil
}
