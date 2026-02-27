package main

import (
	"fmt"
	"strconv"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) sendWelcome(message *tgbotapi.Message) {
	msg := tgbotapi.NewMessage(message.Chat.ID,
		"👋 Добро пожаловать в бот для записи на квизы!\n\n"+
			"Доступные команды:\n"+
			"/create_quiz - Создать новый квиз\n"+
			"/my_quizzes - Мои записи\n"+
			"/available_quizzes - Доступные квизы\n"+
			"/help - Помощь")

	if message.Chat.IsGroup() || message.Chat.IsSuperGroup() {
		msg.Text = "👋 Привет! Я бот для записи на квизы.\n" +
			"Напишите мне в личные сообщения для взаимодействия."
	}

	h.bot.Send(msg)
}

func (h *Handler) sendHelp(message *tgbotapi.Message) {
	msg := tgbotapi.NewMessage(message.Chat.ID,
		"📚 Доступные команды:\n\n"+
			"/create_quiz - Создать новый квиз\n"+
			"/my_quizzes - Показать все квизы, на которые вы записаны\n"+
			"/available_quizzes - Показать доступные для записи квизы\n"+
			"/help - Показать это сообщение")

	h.bot.Send(msg)
}

func (h *Handler) startCreateQuiz(message *tgbotapi.Message) {
	state := &UserState{
		State:    "waiting_organizer",
		QuizData: &Quiz{},
		TempData: make(map[string]interface{}),
	}

	h.storage.SetUserState(message.From.ID, state)

	// Получаем последнего организатора для этого пользователя
	lastOrg := h.storage.GetLastInput(message.From.ID, "organizer")

	// Создаем клавиатуру с организаторами
	var keyboard [][]tgbotapi.InlineKeyboardButton

	for _, org := range h.storage.GetOrganizers() {
		keyboard = append(keyboard, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(org.Name, fmt.Sprintf("select_organizer:%s", org.Name)),
		))
	}

	keyboard = append(keyboard, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("➕ Добавить нового", "select_organizer:new"),
	))

	msg := tgbotapi.NewMessage(message.Chat.ID, "Выберите организатора квиза:")
	if lastOrg != nil {
		msg.Text = fmt.Sprintf("Выберите организатора квиза (последний: %v):", lastOrg)
	}

	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(keyboard...)
	h.bot.Send(msg)
}

func (h *Handler) handleState(message *tgbotapi.Message, state *UserState) {
	switch state.State {
	case "waiting_organizer":
		h.handleOrganizerInput(message, state)
	case "waiting_location":
		h.handleLocationInput(message, state)
	case "waiting_topic":
		h.handleTopicInput(message, state)
	case "waiting_price":
		h.handlePriceInput(message, state)
	case "waiting_datetime":
		h.handleDateTimeInput(message, state)
	case "waiting_max_participants":
		h.handleMaxParticipantsInput(message, state)
	}
}

func (h *Handler) handleOrganizerInput(message *tgbotapi.Message, state *UserState) {
	// Этот метод вызывается только для текстового ввода нового организатора
	if org, exists := h.storage.FindOrganizerByName(message.Text); exists {
		state.QuizData.Organizer = org
	} else {
		// Создаем нового организатора
		org := h.storage.AddOrganizer(message.Text)
		state.QuizData.Organizer = org
	}

	h.storage.SetLastInput(message.From.ID, "organizer", state.QuizData.Organizer.Name)

	// Переходим к следующему шагу
	state.State = "waiting_location"
	h.storage.SetUserState(message.From.ID, state)

	lastLocation := h.storage.GetLastInput(message.From.ID, "location")
	msgText := "🏢 Введите место проведения квиза:"
	if lastLocation != nil {
		msgText = fmt.Sprintf("🏢 Введите место проведения квиза (последнее: %v):", lastLocation)
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
	h.bot.Send(msg)
}

func (h *Handler) handleLocationInput(message *tgbotapi.Message, state *UserState) {
	state.QuizData.Location = message.Text
	h.storage.SetLastInput(message.From.ID, "location", message.Text)

	state.State = "waiting_topic"
	h.storage.SetUserState(message.From.ID, state)

	lastTopic := h.storage.GetLastInput(message.From.ID, "topic")
	msgText := "📚 Введите тематику квиза:"
	if lastTopic != nil {
		msgText = fmt.Sprintf("📚 Введите тематику квиза (последняя: %v):", lastTopic)
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
	h.bot.Send(msg)
}

func (h *Handler) handleTopicInput(message *tgbotapi.Message, state *UserState) {
	state.QuizData.Topic = message.Text
	h.storage.SetLastInput(message.From.ID, "topic", message.Text)

	state.State = "waiting_price"
	h.storage.SetUserState(message.From.ID, state)

	lastPrice := h.storage.GetLastInput(message.From.ID, "price")
	msgText := "💰 Введите сумму к оплате (в рублях):"
	if lastPrice != nil {
		msgText = fmt.Sprintf("💰 Введите сумму к оплате (последняя: %v руб.):", lastPrice)
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
	h.bot.Send(msg)
}

func (h *Handler) handlePriceInput(message *tgbotapi.Message, state *UserState) {
	price, err := strconv.ParseFloat(message.Text, 64)
	if err != nil {
		msg := tgbotapi.NewMessage(message.Chat.ID, "❌ Пожалуйста, введите корректное число")
		h.bot.Send(msg)
		return
	}

	state.QuizData.Price = price
	h.storage.SetLastInput(message.From.ID, "price", price)

	state.State = "waiting_datetime"
	h.storage.SetUserState(message.From.ID, state)

	lastDateTime := h.storage.GetLastInput(message.From.ID, "datetime")
	msgText := "📅 Введите дату и время проведения (в формате ДД.ММ.ГГГГ ЧЧ:ММ):"
	if lastDateTime != nil {
		msgText = fmt.Sprintf("📅 Введите дату и время проведения (последнее: %v):", lastDateTime)
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
	h.bot.Send(msg)
}

func (h *Handler) handleDateTimeInput(message *tgbotapi.Message, state *UserState) {
	// Парсим дату и время
	datetime, err := time.Parse("02.01.2006 15:04", message.Text)
	if err != nil {
		msg := tgbotapi.NewMessage(message.Chat.ID,
			"❌ Неверный формат. Пожалуйста, используйте формат: ДД.ММ.ГГГГ ЧЧ:ММ\n"+
				"Пример: 25.12.2023 19:00")
		h.bot.Send(msg)
		return
	}

	state.QuizData.DateTime = datetime
	h.storage.SetLastInput(message.From.ID, "datetime", message.Text)

	state.State = "waiting_max_participants"
	h.storage.SetUserState(message.From.ID, state)

	lastMax := h.storage.GetLastInput(message.From.ID, "max_participants")
	msgText := "👥 Введите максимальное количество участников:"
	if lastMax != nil {
		msgText = fmt.Sprintf("👥 Введите максимальное количество участников (последнее: %v):", lastMax)
	}

	msg := tgbotapi.NewMessage(message.Chat.ID, msgText)
	h.bot.Send(msg)
}

func (h *Handler) handleMaxParticipantsInput(message *tgbotapi.Message, state *UserState) {
	maxParticipants, err := strconv.Atoi(message.Text)
	if err != nil || maxParticipants <= 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, "❌ Пожалуйста, введите положительное число")
		h.bot.Send(msg)
		return
	}

	state.QuizData.MaxParticipants = maxParticipants
	state.QuizData.CreatedBy = message.From.ID
	state.QuizData.Participants = make(map[int64]bool) // Инициализируем map участников
	h.storage.SetLastInput(message.From.ID, "max_participants", maxParticipants)

	// Сохраняем квиз
	h.storage.CreateQuiz(state.QuizData)

	// Очищаем состояние - ВАЖНО: делаем это ДО отправки сообщения
	h.storage.ClearUserState(message.From.ID)

	// Отправляем подтверждение
	msg := tgbotapi.NewMessage(message.Chat.ID,
		fmt.Sprintf("✅ Квиз успешно создан!\n\n"+
			"Организатор: %s\n"+
			"Место: %s\n"+
			"Тема: %s\n"+
			"Стоимость: %.2f руб.\n"+
			"Дата: %s\n"+
			"Макс. участников: %d\n\n"+
			"Используйте /available_quizzes чтобы увидеть все квизы",
			state.QuizData.Organizer.Name,
			state.QuizData.Location,
			state.QuizData.Topic,
			state.QuizData.Price,
			state.QuizData.DateTime.Format("02.01.2006 15:04"),
			state.QuizData.MaxParticipants))

	// Добавляем клавиатуру для быстрого перехода
	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("/available_quizzes"),
			tgbotapi.NewKeyboardButton("/my_quizzes"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("/create_quiz"),
			tgbotapi.NewKeyboardButton("/help"),
		),
	)
	msg.ReplyMarkup = keyboard

	h.bot.Send(msg)
}

func (h *Handler) selectOrganizer(userID int64, orgName string, query *tgbotapi.CallbackQuery) {
	state, exists := h.storage.GetUserState(userID)
	if !exists {
		return
	}

	if orgName == "new" {
		// Ждем ввод нового организатора
		msg := tgbotapi.NewMessage(query.Message.Chat.ID, "✏️ Введите название нового организатора:")
		h.bot.Send(msg)
		return
	}

	// Ищем выбранного организатора
	if org, exists := h.storage.FindOrganizerByName(orgName); exists {
		state.QuizData.Organizer = org
		h.storage.SetLastInput(userID, "organizer", org.Name)

		// Переходим к следующему шагу
		state.State = "waiting_location"
		h.storage.SetUserState(userID, state)

		lastLocation := h.storage.GetLastInput(userID, "location")
		msgText := "🏢 Введите место проведения квиза:"
		if lastLocation != nil {
			msgText = fmt.Sprintf("🏢 Введите место проведения квиза (последнее: %v):", lastLocation)
		}

		// Удаляем предыдущее сообщение с выбором организатора
		h.bot.Request(tgbotapi.NewDeleteMessage(query.Message.Chat.ID, query.Message.MessageID))

		msg := tgbotapi.NewMessage(query.Message.Chat.ID, msgText)
		h.bot.Send(msg)
	}
}
