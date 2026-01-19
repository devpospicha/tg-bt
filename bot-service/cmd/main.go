package main

import (
	telegrambot "bot-service/lib/bot"
	modelInit "bot-service/lib/models"
	telegramRepo "bot-service/lib/repository"
	telegramService "bot-service/lib/services"
	"bot-service/utils"
	"context"
	"log" // Added for HTTP handling
	"os"
	"os/signal"
	"syscall"
	// Keep this for regular bot
	// Assuming you use Gin for your router
)

// Main function to initialize and start services
func main() {
	// Initialize app configuration and database
	cfg, db := InitConfigAndDatabase() // Assuming this function is defined elsewhere

	// Initialize your transaction repository and service
	tgRepo := telegramRepo.NewTransactionRepository(db)
	tgService := telegramService.NewTransactionService(tgRepo)
	modelInit.MigrateBotTable(db) // Assuming this migrates tables for your transaction service
	for _, botConfig := range cfg.Telegram.Bots {
		if !botConfig.Status {
			log.Printf("Skipping bot %s (status: false)", botConfig.Name)
			continue
		}

		log.Printf("Initializing Telegram bot: %s", botConfig.Name)
		// Initialize and start the bot
		bot, _ := telegrambot.NewBotService(botConfig.Name, botConfig.Token, botConfig.Debug, tgService)
		go bot.Start()

		log.Printf("Bot %s started successfully", botConfig.Name)
	}
	for _, acc := range cfg.Telegram.Account {
		if !acc.Status {
			log.Printf("Skipping userbot %s (status: false)", acc.Name)
			continue
		}
		log.Printf("Initializing Telegram userbot: %s", acc.Name)
		userBot, err := telegrambot.NewTgService(
			acc.Name,
			acc.AppID,
			acc.ApiHash,
			acc.PhoneNumber,
			acc.SessionFile,
			true,
			tgService,
		)
		if err != nil {
			log.Fatalf("Failed to create userbot service: %v", err)
		}
		go userBot.Start()
	}

	/*
		apiHash := "af1af0f4b7730cd7a056fcbc1f079c57" // Replace with your actual API Hash
		phoneNumber := "+85577378141"                 // Replace with your actual phone number
		sessionFile := "/app/userbot.session"         // Path inside the Docker container for session file
		log.Println("Initializing Telegram userbot...")

		userBot, err := telegrambot.NewTgService(
			"MyUserBot", // A name for your userbot instance
			23978150,    // Your Telegram App ID
			apiHash,
			phoneNumber,
			sessionFile,
			true,      // Debug mode enabled
			tgService, // Pass in your transaction service
		)
		if err != nil {
			log.Fatalf("Failed to create userbot service: %v", err)
		}
		go userBot.Start()
	*/
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigCh
		utils.WarnLog("Received signal: %s", sig.String())
		cancel() // Trigger context cancellation
	}()

	// Initialize other services and routes
	services := InitServices(db, cfg)
	router := InitRoutes(cfg, services)

	go func() {
		log.Println("      \n                   * \n.         * *A* *\n.        *A* **=** *A*\n        *\"\"\"* *|\"\"\"|* *\"\"\"*\n       *|***|* *|*+*|* *|***|*\n*********\"\"\"*___*//+\\\\*___*\"\"\"*********\n@@@@@@@@@@@@@@@@//   \\\\@@@@@@@@@@@@@@@@@\n###############||ព្រះពុទ្ធ||#################\nTTTTTTTTTTTTTTT||ព្រះធម័||TTTTTTTTTTTTTTTTT\nLLLLLLLLLLLLLL//ព្រះសង្ឃ\\\\LLLLLLLLLLLLLLLLL\n៚ សូមប្រោសប្រទានពរឱ្យប្រតិប័ត្តិការណ៍ប្រព្រឹត្តទៅជាធម្មតា ៚ \n៚ ជោគជ័យ   //  ៚សិរីសួរស្តី \\\\   ៚សុវត្តិភាព \n___________//___៚(♨️)៚__\\\\____________\n៚Application Service is Running Port: 80 ")
		log.Printf("HTTP server running on port %s", cfg.Service.Port)

		if err := StartHTTPServer(cfg.Service.Port, router); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()
	<-ctx.Done()
	utils.InfoLog("Shutting down service...", "")
}

type Config struct {
	Service struct {
		Port string
	}
	Telegram struct {
		Bots []struct {
			Name   string
			Token  string
			Debug  bool
			Status bool
		}
	}
}
