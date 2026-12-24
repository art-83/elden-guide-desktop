// Command wiki builds, checks, packs and installs wiki databases without the desktop.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/art-83/elden-guide-desktop/src/core/wiki"
	"github.com/art-83/elden-guide-desktop/src/core/wiki/bundle"
)

const usage = "usage: wiki <build|check|pack|install> [options]"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	flags := flag.NewFlagSet("wiki "+args[0], flag.ContinueOnError)
	var execute func() error
	switch args[0] {
	case "build":
		source := flags.String("source", "", "Folder of HTML, Markdown or text pages")
		out := flags.String("out", "", "New database file")
		execute = func() error {
			if *source == "" || *out == "" {
				return errors.New("build needs -source FOLDER and -out FILE")
			}
			info, err := bundle.Build(ctx, *source, *out)
			if err == nil {
				log.Printf("Wrote %d pages to %s", info.Pages, *out)
			}
			return err
		}
	case "check":
		file := flags.String("file", "", "Wiki database")
		execute = func() error {
			if *file == "" {
				return errors.New("check needs -file FILE")
			}
			info, problems, err := bundle.Check(ctx, *file)
			for _, problem := range problems {
				fmt.Println("-", problem)
			}
			if err != nil {
				return fmt.Errorf("the application would refuse this database: %w", err)
			}
			if len(problems) > 0 {
				return fmt.Errorf("the database can be imported but breaks the contract in %d ways", len(problems))
			}
			log.Printf("%d pages follow the contract (vectors: %t)", info.Pages, info.Vectors)
			return nil
		}
	case "pack":
		root := flags.String("root", ".", "Directory containing data and static")
		out := flags.String("out", "", "New package file")
		images := flags.String("images", "maps", "Images to include: maps or all")
		execute = func() error {
			if *out == "" || *images != "maps" && *images != "all" {
				return errors.New("pack needs -out FILE and -images maps or all")
			}
			info, err := bundle.Export(ctx, *root, *out, *images == "all")
			if err == nil {
				log.Printf("Packed %d pages in %s (vectors: %t)", info.Pages, *out, info.Vectors)
			}
			return err
		}
	case "install":
		root := flags.String("root", ".", "Directory that receives data and static")
		file := flags.String("file", "", "Package, wiki database, folder of pages or zip of that folder")
		execute = func() error {
			if *file == "" {
				return errors.New("install needs -file FILE")
			}
			store := wiki.New(filepath.Join(*root, "data", "sqlite", "wiki.sqlite"), nil)
			defer store.Close()
			info, err := bundle.NewInstaller(*root, store).Install(ctx, *file)
			if err == nil {
				log.Printf("Installed %d pages (vectors: %t)", info.Pages, info.Vectors)
			}
			return err
		}
	case "-h", "--help", "help":
		fmt.Println(usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	return execute()
}
