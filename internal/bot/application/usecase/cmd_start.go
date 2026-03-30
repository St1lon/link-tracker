package usecase

func (uc *BotUseCase) handleStart(userName string) string {
	if userName == "" {
		userName = "пользователь"
	}
	return "Добро пожаловать, " + userName + "!\n" +
		"Я — LinkTracker бот. Я помогу вам отслеживать изменения на веб-страницах.\n" +
		"Используйте /help, чтобы посмотреть доступные команды."
}
