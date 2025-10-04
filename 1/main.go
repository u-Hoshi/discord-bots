package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

// 既存: 単体→複数定義へ
var commands = []*discordgo.ApplicationCommand{
	{
		Name:        "hello",
		Description: "挨拶を返します",
	},
	{
		Name:        "hello2",
		Description: "マルチセレクトを返す(最大25個)",
	},
	{
		Name:        "hello3",
		Description: "ボタンを返す(最大5個)",
	},
}

func main() {
	godotenv.Load()
	appID := os.Getenv(("APPLICATION_ID"))
	token := os.Getenv("DISCORD_TOKEN")
	if appID == "" {
		log.Fatal("APPLICATION_IDが未設定です。")
	}
	if token == "" {
		log.Fatal("DISCORD TOKENが未設定です。")
	}
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("セッションの作成に失敗しました: %v", err)
	}

	dg.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent

	// メッセージ受信時のハンドラを追加
	dg.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author.Bot {
			return
		}
		if m.Content == "!ping" {
			_, _ = s.ChannelMessageSend(m.ChannelID, "Pong!")
		}
	})

	// スラッシュコマンドのハンドラ
	dg.AddHandler((func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type != discordgo.InteractionApplicationCommand {
			return
		}
		var response *discordgo.InteractionResponse
		switch i.ApplicationCommandData().Name {

		case "hello":
			_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "やっほー‼️‼️‼️",
				},
			})
		case "hello2":
			minValues := 1
			response = &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Now let's see how the multi-item select menu works: " +
						"try generating your own stackoverflow search link",
					Flags: discordgo.MessageFlagsEphemeral,
					Components: []discordgo.MessageComponent{
						discordgo.ActionsRow{
							Components: []discordgo.MessageComponent{
								discordgo.SelectMenu{
									CustomID:    "stackoverflow_tags",
									Placeholder: "Select tags to search on StackOverflow",
									// This is where confusion comes from. If you don't specify these things you will get single item select.
									// These fields control the minimum and maximum amount of selected items.
									MinValues: &minValues,
									MaxValues: 3,
									Options: []discordgo.SelectMenuOption{
										{
											Label:       "Go",
											Description: "Simple yet powerful programming language",
											Value:       "go",
											// Default works the same for multi-select menus.
											Default: false,
											Emoji: &discordgo.ComponentEmoji{
												Name: "🦦",
											},
										},
										{
											Label:       "JS",
											Description: "Multiparadigm OOP language",
											Value:       "javascript",
											Emoji: &discordgo.ComponentEmoji{
												Name: "🟨",
											},
										},
										{
											Label:       "Python",
											Description: "OOP prototyping programming language",
											Value:       "python",
											Emoji: &discordgo.ComponentEmoji{
												Name: "🐍",
											},
										},
										{
											Label:       "Web",
											Description: "Web related technologies",
											Value:       "web",
											Emoji: &discordgo.ComponentEmoji{
												Name: "🌐",
											},
										},
										{
											Label:       "Desktop",
											Description: "Desktop applications",
											Value:       "desktop",
											Emoji: &discordgo.ComponentEmoji{
												Name: "💻",
											},
										},
									},
								},
							},
						},
					},
				},
			}
		case "hello3":
			_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Are you comfortable with buttons and other message components?",
					Flags:   discordgo.MessageFlagsEphemeral,
					// Buttons and other components are specified in Components field.
					Components: []discordgo.MessageComponent{
						// ActionRow is a container of all buttons within the same row.
						discordgo.ActionsRow{
							Components: []discordgo.MessageComponent{
								discordgo.Button{
									// Label is what the user will see on the button.
									Label: "Yes",
									// Style provides coloring of the button. There are not so many styles tho.
									Style: discordgo.SuccessButton,
									// Disabled allows bot to disable some buttons for users.
									Disabled: false,
									// CustomID is a thing telling Discord which data to send when this button will be pressed.
									CustomID: "fd_yes",
								},
								discordgo.Button{
									Label:    "No",
									Style:    discordgo.DangerButton,
									Disabled: false,
									CustomID: "fd_no",
								},
								discordgo.Button{
									Label:    "I don't know",
									Style:    discordgo.LinkButton,
									Disabled: false,
									// Link buttons don't require CustomID and do not trigger the gateway/HTTP event
									URL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
									Emoji: &discordgo.ComponentEmoji{
										Name: "🤷",
									},
								},
							},
						},
						// The message may have multiple actions rows.
						discordgo.ActionsRow{
							Components: []discordgo.MessageComponent{
								discordgo.Button{
									Label:    "Discord Developers server",
									Style:    discordgo.LinkButton,
									Disabled: false,
									URL:      "https://discord.gg/discord-developers",
								},
							},
						},
					},
				},
			})
		}

		err := s.InteractionRespond(i.Interaction, response)
		if err != nil {
			panic(err)
		}
	}))

	// グローバル登録 (複数ループ)
	for _, c := range commands {
		newCmd, err := dg.ApplicationCommandCreate(appID, "", c)
		if err != nil {
			log.Fatalf("コマンド登録失敗 (%s): %v", c.Name, err)
		}
		log.Printf("登録: /%s\n", newCmd.Name)
	}

	// アプリケーション起動時に呼ばれる

	if err = dg.Open(); err != nil {
		log.Fatalf("接続エラー: %v", err)
	}

	defer dg.Close()

	log.Println("Bot 起動中 Ctrl+Cで終了")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("終了🍎")
}
