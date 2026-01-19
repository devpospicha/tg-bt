package bot

import (
	"fmt"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *Bot) HandleCallbackQuery(botAPI *tgbotapi.BotAPI, callbackQuery *tgbotapi.CallbackQuery) {
	callback := tgbotapi.NewCallback(callbackQuery.ID, "")
	if _, err := botAPI.Request(callback); err != nil {
		log.Printf("Failed to answer callback query: %v", err)
	}

	if callbackQuery.Message == nil {
		log.Printf("Callback query message is nil for query ID: %s", callbackQuery.ID)
		return
	}

	chatID := callbackQuery.Message.Chat.ID
	messageIDToDelete := callbackQuery.Message.MessageID
	callbackData := callbackQuery.Data
	username := callbackQuery.From.FirstName
	if callbackQuery.From.LastName != "" {
		username += " " + callbackQuery.From.LastName
	}

	escapedUsername := EscapeMarkdownV2(username)

	log.Printf("DEBUG: Received callback from %s with data: %s", escapedUsername, callbackData)

	deleteConfig := tgbotapi.NewDeleteMessage(chatID, messageIDToDelete)
	_, err := botAPI.Request(deleteConfig)
	if err != nil {
		log.Printf("ERROR: Failed to delete button message (ID: %d) in chat %d after callback from %s: %v",
			messageIDToDelete, chatID, escapedUsername, err)
	} else {
		log.Printf("DEBUG: Successfully deleted button message (ID: %d) in chat %d.", messageIDToDelete, chatID)
	}

	var reportContent string
	switch callbackData {
	case "report_today":
		reportContent = fmt.Sprintf(" %s, របាយការណ៍ *ថ្ងៃនេះ* :\n\n"+
			"\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\\n"+ // <-- FIXED: Each hyphen is escaped
			"📊 **Sales:** $1,500\n"+
			"📈 **Transactions:** 75\n"+
			"👥 **New Customers:** 10", escapedUsername)
		log.Printf("DEBUG: Prepared 'Today Report' content for %s", escapedUsername)
	case "report_yesterday":
		reportContent = fmt.Sprintf(" %s, របាយការណ៍ *ម្សិលមិញ* \\(Placeholder\\):\n\n"+
			"\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\-\\\n"+ // <-- FIXED: Each hyphen is escaped
			"📊 **Sales:** $1,200\n"+
			"📈 **Transactions:** 60\n"+
			"👥 **New Customers:** 8", escapedUsername)
		log.Printf("DEBUG: Prepared 'Yesterday Report' content for %s", escapedUsername)
	default:
		reportContent = "សូមទោស, an unknown report type was selected."
		log.Printf("DEBUG: Unknown callback data received: %s", callbackData)
	}

	if reportContent == "" || reportContent == "សូមទោស, an unknown report type was selected." { // Corrected default message check
		reportContent = "សូមទោស,មិនមាន របាយការណ៍ទេ"
		log.Printf("DEBUG: Report content is empty or default error message. Not sending report.")
	}

	reportMsg := tgbotapi.NewMessage(chatID, reportContent)
	reportMsg.ParseMode = tgbotapi.ModeMarkdownV2

	log.Printf("DEBUG: Attempting to send report message to chat %d with content length %d.", chatID, len(reportContent))

	if _, err := botAPI.Send(reportMsg); err != nil {
		log.Printf("CRITICAL ERROR: Failed to send report message to chat %d: %v", chatID, err)
	} else {
		log.Printf("DEBUG: Report message successfully sent to chat %d.", chatID)
	}
}
