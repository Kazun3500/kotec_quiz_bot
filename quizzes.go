package main

import (
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) showAvailableQuizzes(message *tgbotapi.Message) {
	quizzes := h.storage.GetActiveQuizzes()

	if len(quizzes) == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, "📭 На данный момент нет доступных квизов")
		h.bot.Send(msg)
		return
	}

	for _, quiz := range quizzes {
		h.sendQuizInfo(message.Chat.ID, quiz)
	}
}

func (h *Handler) showMyQuizzes(message *tgbotapi.Message) {
	userQuizzes := h.storage.GetUserQuizzes(message.From.ID)

	if len(userQuizzes) == 0 {
		msg := tgbotapi.NewMessage(message.Chat.ID, "📭 Вы еще не записаны ни на один квиз")
		h.bot.Send(msg)
		return
	}

	for _, quiz := range userQuizzes {
		msg := h.formatQuizMessage(quiz)
		msg.ChatID = message.Chat.ID

		// Добавляем кнопку для отмены записи
		keyboard := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("❌ Отменить запись", fmt.Sprintf("unregister:%s", quiz.ID)),
			),
		)
		msg.ReplyMarkup = keyboard

		h.bot.Send(msg)
	}
}

func (h *Handler) sendQuizInfo(chatID int64, quiz *Quiz) {
	msg := h.formatQuizMessage(quiz)
	msg.ChatID = chatID

	// Добавляем кнопки регистрации
	var buttons []tgbotapi.InlineKeyboardButton

	if len(quiz.Participants) < quiz.MaxParticipants {
		buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData("✅ Записаться", fmt.Sprintf("register:%s", quiz.ID)))
	}

	buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData("👁 Подробнее", fmt.Sprintf("view_quiz:%s", quiz.ID)))

	keyboard := tgbotapi.NewInlineKeyboardMarkup(buttons)
	msg.ReplyMarkup = keyboard

	h.bot.Send(msg)
}

func (h *Handler) formatQuizMessage(quiz *Quiz) tgbotapi.MessageConfig {
	registered := len(quiz.Participants)

	text := fmt.Sprintf("🎯 <b>Квиз: %s</b>\n\n"+
		"🏢 Организатор: %s\n"+
		"📍 Место: %s\n"+
		"📚 Тема: %s\n"+
		"💰 Стоимость: %.2f руб.\n"+
		"📅 Дата и время: %s\n"+
		"👥 Участники: %d/%d\n",
		quiz.Topic,
		quiz.Organizer.Name,
		quiz.Location,
		quiz.Topic,
		quiz.Price,
		quiz.DateTime.Format("02.01.2006 15:04"),
		registered,
		quiz.MaxParticipants)

	if registered == quiz.MaxParticipants {
		text += "\n⚠️ Квиз заполнен!"
	}

	return tgbotapi.NewMessage(0, text)
}

func (h *Handler) viewQuizDetails(quizID string, query *tgbotapi.CallbackQuery) {
	quiz, exists := h.storage.GetQuiz(quizID)
	if !exists {
		msg := tgbotapi.NewMessage(query.Message.Chat.ID, "❌ Квиз не найден")
		h.bot.Send(msg)
		return
	}

	msg := h.formatQuizMessage(quiz)
	msg.ChatID = query.Message.Chat.ID

	// Добавляем расширенную информацию
	registered := len(quiz.Participants)
	msg.Text += "\n\n👥 Записавшиеся участники:\n"

	if registered == 0 {
		msg.Text += "Пока нет записавшихся"
	} else {
		for userID := range quiz.Participants {
			if user, exists := h.storage.users[userID]; exists {
				name := user.FirstName
				if user.LastName != "" {
					name += " " + user.LastName
				}
				msg.Text += fmt.Sprintf("• %s\n", name)
			}
		}
	}

	// Кнопки действий
	var buttons [][]tgbotapi.InlineKeyboardButton

	// Проверяем, записан ли пользователь
	if _, registered := quiz.Participants[query.From.ID]; registered {
		buttons = append(buttons, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("❌ Отменить запись", fmt.Sprintf("unregister:%s", quiz.ID)),
		))
	} else if len(quiz.Participants) < quiz.MaxParticipants {
		buttons = append(buttons, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("✅ Записаться", fmt.Sprintf("register:%s", quiz.ID)),
		))
	}

	buttons = append(buttons, tgbotapi.NewInlineKeyboardRow(
		tgbotapi.NewInlineKeyboardButtonData("◀️ Назад", "back_to_menu"),
	))

	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(buttons...)

	// Редактируем сообщение
	editMsg := tgbotapi.NewEditMessageText(
		query.Message.Chat.ID,
		query.Message.MessageID,
		msg.Text,
	)
	editMsg.ParseMode = "HTML"
	editMsg.ReplyMarkup = msg.ReplyMarkup.(*tgbotapi.InlineKeyboardMarkup)

	h.bot.Send(editMsg)
}

func (h *Handler) registerToQuiz(userID int64, quizID string, query *tgbotapi.CallbackQuery) {
	err := h.storage.RegisterUserToQuiz(userID, quizID)

	var text string
	if err != nil {
		text = fmt.Sprintf("❌ Ошибка: %s", err.Error())
	} else {
		text = "✅ Вы успешно записаны на квиз!"
	}

	msg := tgbotapi.NewMessage(query.Message.Chat.ID, text)
	h.bot.Send(msg)

	// Обновляем отображение квиза
	h.viewQuizDetails(quizID, query)
}

func (h *Handler) unregisterFromQuiz(userID int64, quizID string, query *tgbotapi.CallbackQuery) {
	err := h.storage.UnregisterUserFromQuiz(userID, quizID)

	var text string
	if err != nil {
		text = fmt.Sprintf("❌ Ошибка: %s", err.Error())
	} else {
		text = "✅ Запись отменена"
	}

	msg := tgbotapi.NewMessage(query.Message.Chat.ID, text)
	h.bot.Send(msg)

	// Обновляем отображение квиза
	h.viewQuizDetails(quizID, query)
}

func (h *Handler) backToMenu(query *tgbotapi.CallbackQuery) {
	msg := tgbotapi.NewMessage(query.Message.Chat.ID,
		"Главное меню. Выберите действие:")

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📋 Доступные квизы", "available_quizzes"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📝 Мои записи", "my_quizzes"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("➕ Создать квиз", "create_quiz"),
		),
	)

	msg.ReplyMarkup = keyboard

	// Редактируем сообщение или отправляем новое
	if query.Message != nil {
		editMsg := tgbotapi.NewEditMessageText(
			query.Message.Chat.ID,
			query.Message.MessageID,
			msg.Text,
		)
		editMsg.ReplyMarkup = &keyboard
		h.bot.Send(editMsg)
	} else {
		h.bot.Send(msg)
	}
}
