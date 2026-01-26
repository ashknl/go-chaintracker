package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"discordbot/database"

	"github.com/bwmarrin/discordgo"
)

func main() {
	// Initialize database
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Error initializing database: %v", err)
	}
	defer db.Close()
	// Prompt for the bot token
	fmt.Print("Enter your Discord bot token: ")
	var token string

	_, err = fmt.Scanln(&token)
	if err != nil {
		log.Fatalf("Failed to read token: %v", err)
	}

	// Create a new Discord session using the provided bot token.
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("Error creating Discord session: %v", err)
	}

	// Register the messageCreate func as a callback for messageCreate events.
	dg.AddHandler(ready)
	dg.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		interactionCreate(s, i, db)
	})

	// In this example, we only care about receiving events.
	dg.Identify.Intents = discordgo.IntentsGuildMessages

	// Open a websocket connection to Discord and begin listening.
	err = dg.Open()
	if err != nil {
		log.Fatalf("Error opening connection: %v", err)
	}

	// Register the slash command
	log.Println("Adding commands...")
	commands := []*discordgo.ApplicationCommand{
		{
			Name:        "echo",
			Description: "Responds with your message",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "message",
					Description: "The message to echo",
					Required:    true,
				},
			},
		},
		{
			Name:        "adduser",
			Description: "Adds a new user",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "username",
					Description: "The username to add",
					Required:    true,
				},
			},
		},
		{
			Name:        "listusers",
			Description: "Lists all registered users",
		},
		{
			Name:        "deleteuser",
			Description: "Deletes a user",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "username",
					Description: "The username to delete",
					Required:    true,
				},
			},
		},
	}
	registeredCommands, err := dg.ApplicationCommandBulkOverwrite(dg.State.User.ID, "", commands)
	if err != nil {
		log.Fatalf("Cannot create commands: %v", err)
	}
	log.Println("Commands added")

	// Wait here until CTRL-C or other term signal is received.
	fmt.Println("Bot is now running. Press CTRL-C to exit.")
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt, os.Kill)
	<-sc

	// Cleanly close down the Discord session.
	log.Println("Removing commands...")
	for _, v := range registeredCommands {
		err := dg.ApplicationCommandDelete(dg.State.User.ID, "", v.ID)
		if err != nil {
			log.Panicf("Cannot delete '%v' command: %v", v.Name, err)
		}
	}
	log.Println("Commands removed.")
	dg.Close()
}

func ready(s *discordgo.Session, event *discordgo.Ready) {
	// Set the bot's presence.
	log.Println("Bot is ready!")
}

func interactionCreate(s *discordgo.Session, i *discordgo.InteractionCreate, db *sql.DB) {
	if i.Type == discordgo.InteractionApplicationCommand {
		switch i.ApplicationCommandData().Name {
		case "echo":
			// Get the message from the options
			var message string
			for _, option := range i.ApplicationCommandData().Options {
				if option.Name == "message" {
					message = option.StringValue()
				}
			}
			err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: message,
				},
			})
			if err != nil {
				log.Println("Error responding to slash command:", err)
			}
		case "adduser":
			// Get the username from the options
			var username string
			for _, option := range i.ApplicationCommandData().Options {
				if option.Name == "username" {
					username = option.StringValue()
				}
			}

			log.Println("adding user with username: ", username)

			err := database.AddUser(db, username)
			var content string
			if err != nil {
				content = fmt.Sprintf("Error adding user: %v", err)
			} else {
				content = fmt.Sprintf("User %s added successfully", username)
			}
			err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: content,
				},
			})
			if err != nil {
				log.Println("Error responding to slash command /adduser :", err)
			}
		case "listusers":
			users, err := database.GetUsers(db)
			var content string
			if err != nil {
				content = fmt.Sprintf("Error getting users: %v", err)
			} else {
				content = "Registered users:\n"
				for _, user := range users {
					content += fmt.Sprintf("- %s\n", user)
				}
			}
			err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: content,
				},
			})
			if err != nil {
				log.Println("Error responding to slash command /listusers :", err)
			}
		case "deleteuser":
			// Get the username from the options
			var username string
			for _, option := range i.ApplicationCommandData().Options {
				if option.Name == "username" {
					username = option.StringValue()
				}
			}
			err := database.DeleteUser(db, username)
			var content string
			if err != nil {
				content = fmt.Sprintf("Error deleting user: %v", err)
			} else {
				content = fmt.Sprintf("User %s deleted successfully", username)
			}
			err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: content,
				},
			})
			if err != nil {
				log.Println("Error responding to slash command /deleteuser :", err)
			}
		}
	}
}
