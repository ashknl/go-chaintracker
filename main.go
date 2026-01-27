package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"discordbot/cache"
	"discordbot/database"
	"discordbot/monitor"

	"github.com/bwmarrin/discordgo"
)

func main() {
	// Initialize cache
	txCache := cache.NewCache()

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

	dg.Identify.Intents = discordgo.IntentsGuildMessages

	// Open a websocket connection to Discord and begin listening.
	err = dg.Open()
	if err != nil {
		log.Fatalf("Error opening connection: %v", err)
	}

	// Start a goroutine to send messages periodically
	// nolint:all
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			log.Println("-----------------------")
			log.Println("Executing check....")
			log.Println("-----------------------")
			log.Println()

			users, err := database.GetUsers(db)
			if err != nil {
				log.Println("Error getting users:", err)
				continue
			}

			updates, err := monitor.CheckForUpdates(users)
			if err != nil {
				log.Println("Error checking for updates:", err)
				continue
			}

			channelID, err := database.GetChannel(db)
			if err != nil {
				log.Println("Error getting channel:", err)
				continue
			}

			log.Println("Length of updates:", len(updates))

			if channelID != "" {
				for _, update := range updates {
					log.Println("---------------------------------")
					log.Println(update.Username, update.TxHash)
					log.Printf("Hash: %s in cache:%v", update.TxHash, txCache.Exists(update.TxHash))
					log.Println("---------------------------------")
					log.Println()

					if !txCache.Exists(update.TxHash) {
						log.Println("sending embed for ", update.Username, update.TxHash)
						log.Println()
						embed := &discordgo.MessageEmbed{
							Title: "New Action Found!",
							Color: 0x00FFFF, // Cyan Blue
							Fields: []*discordgo.MessageEmbedField{
								{
									Name:   "TxHash",
									Value:  update.TxHash,
									Inline: false,
								},
								{
									Name:   "From",
									Value:  update.From,
									Inline: true,
								},
								{
									Name:   "To",
									Value:  update.To,
									Inline: true,
								},
								{
									Name:   "Data",
									Value:  fmt.Sprintf("```%s```", update.Data),
									Inline: false,
								},
							},
						}
						_, err := dg.ChannelMessageSendEmbed(channelID, embed)
						if err != nil {
							log.Println("Error sending message:", err)
						}
						txCache.Add(update.TxHash, 5*time.Minute)
					}
				}
			}
		}
	}()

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
		{
			Name:        "setchannel",
			Description: "Sets the channel for alerts",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionChannel,
					Name:        "channel",
					Description: "The channel to send alerts to",
					Required:    true,
				},
			},
		},
		{
			Name:        "removechannel",
			Description: "Removes the channel for alerts",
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
		case "setchannel":
			// Get the channel from the options
			var channelID string
			for _, option := range i.ApplicationCommandData().Options {
				if option.Name == "channel" {
					channelID = option.ChannelValue(s).ID
				}
			}
			err := database.SetChannel(db, channelID)
			var content string
			if err != nil {
				content = fmt.Sprintf("Error setting channel: %v", err)
			} else {
				content = fmt.Sprintf("Channel <#%s> set successfully", channelID)
			}
			err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: content,
				},
			})
			if err != nil {
				log.Println("Error responding to slash command /setchannel :", err)
			}
		case "removechannel":
			err := database.RemoveChannel(db)
			var content string
			if err != nil {
				content = fmt.Sprintf("Error removing channel: %v", err)
			} else {
				content = "Channel removed successfully"
			}
			err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: content,
				},
			})
			if err != nil {
				log.Println("Error responding to slash command /removechannel :", err)
			}
		}
	}
}
