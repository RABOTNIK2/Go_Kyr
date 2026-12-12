package server

import (
	"bufio"
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"sync"
)

const addr = "127.0.0.1:8080"

type Status int

const (
	EmptyInput Status = iota
	NotEnoughArgs
	InvalidArgs
	GameAlreadyExist
	GameNotExist
	GameCreated
	JoinedGame
	Leave
	UnknownCommand
	LobbyIsFull
	Winner
	GameEnded
	OK
)

type Game struct{
	number_of_players 		uint
	players 				[]*Player
	word					string
	max_number_of_players 	uint
	name 					string
}

type Player struct{
	conn 	net.Conn
	name	string
	cows	int
	bulls	int
	ishost	bool
	ingame 	bool
}

func My_WriteFile(w *bufio.Writer, message string){
	w.WriteString(message)
	w.Flush()
}

func newUser(conn net.Conn, w *bufio.Writer, r *bufio.Reader) (*Player, Status){
	var username string

	for {
		My_WriteFile(w, "\nUser name(exit to leave): ")
		name, err := r.ReadString('\n')
		if len(strings.TrimSpace(name)) == 0 || err != nil{
			My_WriteFile(w, "\nERROR writing name\n")
			continue
		}

		if name == "exit"{
			return nil, Leave
		}

		username = name
		break
	}

	return &Player{conn: conn, name: username, cows: 0, bulls: 0, ishost: false, ingame: false}, OK
}

var game_list = make(map[string]*Game)

func handleCommand(frame string) (Status, *Game){
	args := strings.Fields(strings.TrimSpace(frame))
	if len(args) == 0{
		return EmptyInput, nil
	}

	switch args[0] {
	case "CREATE":
		if len(args) < 4{
			return NotEnoughArgs, nil
		}

		num, err := strconv.Atoi(args[2])
		if err != nil || num < 1{
			return InvalidArgs, nil
		}

		if _, ok := game_list[args[1]]; ok{
			return GameAlreadyExist, nil
		}

		game := &Game{max_number_of_players: uint(num), name: args[1], number_of_players: uint(num), word: args[3]}

		game_list[args[1]] = game

		return GameCreated, game
	case "JOIN":
		if len(args) < 2{
			return NotEnoughArgs, nil
		}

		if game, ok := game_list[args[1]]; ok{
			if game.max_number_of_players == game.number_of_players{
				return LobbyIsFull, nil
			}

			return JoinedGame, game
		}

		return GameNotExist, nil
	case "LEAVE":
		return Leave, nil
	default:
		return UnknownCommand, nil
	}
}

func gameProcess(game *Game){
	var wg sync.WaitGroup
	for _, v := range game.players{
		if 
		wg.Add(1)
	}
	wg.Wait()
}

func handleConnection(conn net.Conn){
	defer conn.Close()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	user, stat := newUser(conn, writer, reader)
	if stat == Leave{
		return
	}

	My_WriteFile(writer, "\nUsage: CREATE <game name> <number of players> <secret word> | JOIN <game name> | LEAVE\n")

	for {
		frame, err := reader.ReadString('\n')
		if err != nil{
			return
		}

		flag, res := handleCommand(frame)
		switch flag{
		case UnknownCommand:
			My_WriteFile(writer, "Unknow Command\n")
			continue
		case GameNotExist:
			My_WriteFile(writer, "Game doesn't exist\n")
			continue
		case NotEnoughArgs:
			My_WriteFile(writer, "Not enough arguments\n")
			continue
		case GameAlreadyExist:
			My_WriteFile(writer, "Game already created\n")
			continue
		case EmptyInput:
			My_WriteFile(writer, "Input cannot be empty\n")
			continue
		case InvalidArgs:
			My_WriteFile(writer, "Invalid arguments\n")
			continue
		case Leave:
			return
		case JoinedGame:
			user.ingame = true
			res.players = append(res.players, user)
			res.number_of_players++

			gameProcess(res)
		}

	}
}

func main(){
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	listener, err := net.Listen("tcp", addr)
	if err != nil{
		slog.Error("[ERROR] Starting server", "err", err)
		os.Exit(1)
	}
	defer listener.Close()

	slog.Info("Server started")

	go func ()  {
		for {
			conn, err := listener.Accept()
			if err != nil{
				if errors.Is(err, net.ErrClosed){
					return
				}
				slog.Info("[ERROR]", "err", err)
				continue
			}

			go handleConnection(conn)
		}	
	}()

	<- ctx.Done()
}