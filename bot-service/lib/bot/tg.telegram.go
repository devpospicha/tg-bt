package bot

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"

	// Your existing imports
	"bot-service/lib/dtos"
	"bot-service/lib/services"
	"bot-service/utils"
)

// NOTE: MessageData struct is not used in the provided logic, but kept if you need it elsewhere.
type MessageData struct {
	ChatID          string
	ChatTitle       string
	ChatType        string
	SenderID        string
	SenderUsername  string
	SenderFirstName string
	SenderLastName  string
	MessageText     string
	Timestamp       time.Time
	ReceivedAt      time.Time
	IsBot           bool
	RawUpdate       string
}

// BotAccount represents the userbot client.
type BotAccount struct {
	Name               string
	Debug              bool
	AppID              int
	APIHash            string
	PhoneNumber        string
	SessionFile        string
	mu                 sync.Mutex
	TransactionService services.TransactionService
	Client             *telegram.Client
	Dispatcher         *tg.UpdateDispatcher
}

// NewTgService is the constructor for the BotAccount (userbot).
func NewTgService(name string, appID int, apiHash, phoneNumber, sessionFile string, debug bool, trxService services.TransactionService) (*BotAccount, error) {
	// Create a new dispatcher
	dispatcher := tg.NewUpdateDispatcher()

	b := &BotAccount{
		Name:               name,
		Debug:              debug,
		AppID:              appID,
		APIHash:            apiHash,
		PhoneNumber:        phoneNumber,
		SessionFile:        sessionFile,
		TransactionService: trxService,
		Dispatcher:         &dispatcher,
	}

	// Register handlers directly on the dispatcher.
	// The dispatcher will receive updates from the client and call these handlers.
	dispatcher.OnNewChannelMessage(b.onNewChannelMessage)
	dispatcher.OnNewMessage(b.onNewMessage)

	// Create the client with the dispatcher as the update handler
	client := telegram.NewClient(appID, apiHash, telegram.Options{
		SessionStorage: &session.FileStorage{Path: sessionFile},
		UpdateHandler:  dispatcher,
		// Logger:         log.New(os.Stderr, "gotd: ", log.LstdFlags), // Uncomment for verbose logging
	})

	b.Client = client
	return b, nil
}

// Start initiates the userbot connection and message processing.
func (b *BotAccount) Start() {
	log.Printf("Starting userbot %s (gotd/td)...", b.Name)

	if err := b.Client.Run(context.Background(), func(ctx context.Context) error {
		status, err := b.Client.Auth().Status(ctx)
		if err != nil {
			return fmt.Errorf("auth status failed: %w", err)
		}
		if !status.Authorized {
			log.Println("Userbot not authenticated. Starting authentication flow...")
			if err := b.authenticate(ctx); err != nil {
				return fmt.Errorf("userbot authentication failed: %w", err)
			}
			log.Println("Userbot authentication successful!")
		} else {
			log.Printf("Userbot already authenticated as %s.", status.User.Username)
		}

		log.Printf("Userbot %s is now listening for updates...", b.Name)
		<-ctx.Done()
		return ctx.Err()
	}); err != nil {
		log.Fatalf("Userbot client run failed: %v", err)
	}
}

// authenticate handles the interactive authentication flow using the current gotd API.
func (b *BotAccount) authenticate(ctx context.Context) error {
	codeAuthenticator := auth.CodeAuthenticatorFunc(func(ctx context.Context, sentCode *tg.AuthSentCode) (string, error) {
		fmt.Printf("Enter the authentication code for %s: ", b.PhoneNumber)
		code, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(code), nil
	})
	flow := auth.NewFlow(
		auth.Constant(b.PhoneNumber, "", codeAuthenticator),
		auth.SendCodeOptions{},
	)

	// IfNecessary will run the provided authentication flow only if the client is not
	// already authorized.
	return b.Client.Auth().IfNecessary(ctx, flow)
}

// onNewMessage handles new messages from private chats and basic groups.
func (b *BotAccount) onNewMessage(ctx context.Context, e tg.Entities, u *tg.UpdateNewMessage) error {
	b.processIncomingMessage(ctx, e, u.Message)
	return nil
}

// onNewChannelMessage handles new messages from supergroups and channels.
func (b *BotAccount) onNewChannelMessage(ctx context.Context, e tg.Entities, u *tg.UpdateNewChannelMessage) error {
	b.processIncomingMessage(ctx, e, u.Message)
	return nil
}
func ExtractUserID(peer tg.PeerClass) int64 {
	if u, ok := peer.(*tg.PeerUser); ok {
		return u.UserID
	}
	return 0
}
func (b *BotAccount) processIncomingMessage(ctx context.Context, entities tg.Entities, msg tg.MessageClass) {
	m, ok := msg.(*tg.Message)
	if !ok || m.Out {
		return // Skip outgoing or unsupported message types
	}

	// Try to get sender info (but don't fail if missing)
	sender, fromBot := b.getSender(ctx, m, entities)
	senderName := "unknown"
	if sender != nil && sender.Username != "" {
		senderName = sender.Username
	} else if sender != nil {
		senderName = fmt.Sprintf("%s %s", sender.FirstName, sender.LastName)
	} else if m.FromID != nil {
		senderName = fmt.Sprintf("UID:%d", ExtractUserID(m.FromID))
	}

	// Try to get chat info (but don't fail if missing)
	chat, chatType := getChat(m.PeerID, entities)
	chatTitle := "unknown"
	if chat != nil && chat.Title != "" {
		chatTitle = chat.Title
	}

	// Format chat ID
	chatIDStr := "unknown"
	switch p := m.PeerID.(type) {
	case *tg.PeerUser:
		chatIDStr = fmt.Sprintf("%d", p.UserID)
	case *tg.PeerChat:
		chatIDStr = fmt.Sprintf("-%d", p.ChatID)
	case *tg.PeerChannel:
		chatIDStr = fmt.Sprintf("-100%d", p.ChannelID)
	}
	utils.InfoLog(m.Message, fmt.Sprintf("Income Message [Group : %s]", chatIDStr))
	messageText := m.Message
	log.Printf("📥 From '%s' (bot? %t) in %s '%s' (ID: %s): %s",
		senderName, fromBot, chatType, chatTitle, chatIDStr, messageText)

	tranc := []string{messageText}
	parsedResult := []TransactionData{}

	for _, t := range tranc {
		data, err := ParseTransactionText(t)
		if err != nil {
			log.Printf("Error parsing text:\n%s\nError: %v\n", t, err)
			continue
		}
		log.Printf("Parsed TransactionData: %+v", data) // <-- Add this line to check parsed data
		parsedResult = append(parsedResult, data)
	}

	groupID, err := strconv.ParseInt(chatIDStr, 10, 64)
	if err != nil {
		log.Printf("Error converting chat ID '%s' to int64: %v", chatIDStr, err)
		return
	}

	for _, result := range parsedResult {
		if result.TrxID == "" {
			result.TrxID = result.APV

		}

		transactionDTO := &dtos.TransactionCreateDTO{
			GroupID:         groupID,
			TrxID:           result.TrxID,
			Amount:          result.Amount,
			Currency:        result.Currency,
			Sender:          result.Sender,
			Transport:       result.Via,
			APV:             result.APV,
			TransactionDate: result.On,
			TxtRaw:          messageText,
			Bank:            senderName,
		}
		utils.InfoLog(transactionDTO, "TransactionCreateDTO")
		successMsg, err := b.TransactionService.CreateTransaction(transactionDTO)
		if err != nil {
			log.Printf("CRITICAL ERROR: Failed to create transaction for GroupID %d: %v", groupID, err)
			utils.ErrorLog(err.Error(), "CRITICAL ERROR: Failed")
			continue
		}
		utils.InfoLog(successMsg, "Transaction Recorded")
	}

}

func (b *BotAccount) getSender(ctx context.Context, m *tg.Message, entities tg.Entities) (*tg.User, bool) {
	if from, ok := m.FromID.(*tg.PeerUser); ok {
		if u, ok := entities.Users[from.UserID]; ok && u != nil {
			return u, u.Bot
		}

		// Skip fetching bots — we usually can't resolve them without AccessHash
		if from.UserID == 5380318915 {
			log.Printf("Skipping API fetch for bot ID %d (AccessHash unknown)", from.UserID)
			return nil, true
		}

		// Fallback: try fetching via API (⚠️ won't work without AccessHash)
		res, err := b.Client.API().UsersGetUsers(ctx, []tg.InputUserClass{
			&tg.InputUser{UserID: from.UserID, AccessHash: 0}, // 0 means "unknown"
		})
		if err != nil || len(res) == 0 {
			log.Printf("Failed to fetch user %d from API: %v", from.UserID, err)
			return nil, true
		}
		u := res[0].(*tg.User)
		return u, u.Bot
	}
	return nil, false
}

// Helper to get chat info from entities.
func getChat(peerID tg.PeerClass, entities tg.Entities) (chat *tg.Channel, chatType string) {
	switch p := peerID.(type) {
	case *tg.PeerChat:
		c, ok := entities.Chats[p.ChatID]
		if ok {
			return &tg.Channel{Title: c.Title}, "group" // Adapt basic chat to channel-like struct for simplicity
		}
	case *tg.PeerChannel:
		c, ok := entities.Channels[p.ChannelID]
		if ok {
			if c.Megagroup {
				return c, "supergroup"
			}
			return c, "channel"
		}
	case *tg.PeerUser:
		u, ok := entities.Users[p.UserID]
		if ok {
			return &tg.Channel{Title: u.Username}, "private" // Adapt user to channel-like struct
		}
	}
	return nil, "unknown"
}
