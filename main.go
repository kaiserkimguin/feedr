package main

import (
	"fmt"
	"os"
	"database/sql"
	"github.com/kaiserkimguin/feedr/internal/config"
	"github.com/kaiserkimguin/feedr/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	cmds := commands{
		cmdMap: make(map[string]func(*state, command)error),
	}
	var s state
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	s.cfg = &cfg
	db, err := sql.Open("postgres", s.cfg.DbURL)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	dbQueries := database.New(db)
	s.db = dbQueries
	cmds.register("agg", handlerAgg)
	cmds.register("browse", handlerBrowse)
	cmds.register("export", handlerExport)
	args := os.Args
	if len(args) < 2 {
		fmt.Println("not enough arguments provided")
		os.Exit(1)
	}
	cmd := command{
		name:  args[1],
		args: args[2:],
	}
	err = cmds.run(&s, cmd)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	os.Exit(0)
}

type state struct {
	db  *database.Queries
	cfg *config.ConfigJson
}
