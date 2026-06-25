package main

func main(){
	cfg := config.Mustload()

	fmt.Printf(cfg)

	// TODO: init logger : slog

	// TODO: init storage : postgreSQL

	// TODO: init router : chi, *chi renderer

	// TODO: run server
}