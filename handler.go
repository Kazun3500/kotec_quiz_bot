package main

import (
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	bot     *tgbotapi.BotAPI
	storage *Storage
}

func NewHandler(bot *tgbotapi.BotAPI, storage *Storage) *Handler {
	return &Handler{
		bot:     bot,
		storage: storage,
	}
}

func (h *Handler) HandleUpdate(update tgbotapi.Update) {
	if update.Message != nil {
		h.handleMessage(update.Message)
	} else if update.CallbackQuery != nil {
		h.handleCallback(update.CallbackQuery)
	}
}

func (h *Handler) handleMessage(message *tgbotapi.Message) {
	user := h.storage.GetOrCreateUser(
		message.From.ID,
		message.From.UserName,
		message.From.FirstName,
		message.From.LastName,
	)

	// Проверяем состояние пользователя
	if state, exists := h.storage.GetUserState(user.ID); exists {
		h.handleState(message, state)
		return
	}

	// Обработка команд
	switch message.Text {
	case "/start":
		h.sendWelcome(message)
	case "/help":
		h.sendHelp(message)
	case "/create_quiz":
		h.startCreateQuiz(message)
	case "/my_quizzes":
		h.showMyQuizzes(message)
	case "/available_quizzes":
		h.showAvailableQuizzes(message)
	default:
		// Если это не команда, но пользователь не в состоянии - показываем помощь
		if message.Chat.IsGroup() || message.Chat.IsSuperGroup() {
			// В группе игнорируем обычные сообщения
			return
		}
		// В личных сообщениях показываем подсказку
		msg := tgbotapi.NewMessage(message.Chat.ID,
			"❓ Неизвестная команда. Используйте /help для списка команд")
		h.bot.Send(msg)
	}
}

func (h *Handler) handleCallback(query *tgbotapi.CallbackQuery) {
	user := h.storage.GetOrCreateUser(
		query.From.ID,
		query.From.UserName,
		query.From.FirstName,
		query.From.LastName,
	)

	data := strings.Split(query.Data, ":")
	action := data[0]

	switch action {
	case "register":
		if len(data) > 1 {
			h.registerToQuiz(user.ID, data[1], query)
		}
	case "unregister":
		if len(data) > 1 {
			h.unregisterFromQuiz(user.ID, data[1], query)
		}
	case "view_quiz":
		if len(data) > 1 {
			h.viewQuizDetails(data[1], query)
		}
	case "select_organizer":
		if len(data) > 1 {
			h.selectOrganizer(user.ID, data[1], query)
		}
	case "back_to_menu":
		h.backToMenu(query)
	}

	h.bot.Request(tgbotapi.NewCallback(query.ID, ""))
}
