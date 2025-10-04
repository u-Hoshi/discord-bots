package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

var cmd = &discordgo.ApplicationCommand{
	Name:        "hello",
	Description: "挨拶を返します"}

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
		if i.ApplicationCommandData().Name == "hello" {
			_ = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "やっほー‼️‼️‼️‼️‼️‼️"}})
		}
	}))

	// グローバル登録
	newCmd, err := dg.ApplicationCommandCreate(appID, "", cmd)
	if err != nil {
		log.Fatalf("コマンド登録失敗: %v", err)
	}
	log.Printf("登録: /%s \n", newCmd.Name)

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
