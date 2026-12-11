package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	maxbot "github.com/max-messenger/max-bot-api-client-go"
	"github.com/max-messenger/max-bot-api-client-go/schemes"
)

type CatalogItem struct {
	Name  string
	Price string
}

type CatalogSection struct {
	Button string
	Title  string
	Intro  string
	Items  []CatalogItem
	Footer string
}

type OrderDraft struct {
	ID        string
	Step      string
	Name      string
	Phone     string
	Products  string
	Receive   string
	Comment   string
	UpdatedAt time.Time
}

var (
	ordersMu sync.Mutex
	orders   = map[int64]*OrderDraft{}

	adminPostMu sync.Mutex
	adminPosts  = map[int64]bool{}

	receiptMu   sync.Mutex
	receiptWait = map[int64]bool{}
)

var catalog = []CatalogSection{
	{
		Button: "🥩 Свежее мясо",
		Title:  "🥩 Свежее мясо",
		Intro:  "Свежая продукция Alex Kitchen / proМясо",
		Items: []CatalogItem{
			{"Свинина окорок", "422 ₽/кг"},
			{"Свинина грудинка", "443 ₽/кг"},
			{"Свинина лопатка", "422 ₽/кг"},
			{"Свинина шея", "631 ₽/кг"},
			{"Свинина вырезка", "681 ₽/кг"},
			{"Свинина карбонад", "543 ₽/кг"},
			{"Свинина корейка", "531 ₽/кг"},
			{"Свиной задок", "234 ₽/кг"},
			{"Говядина шейный отруб", "956 ₽/кг"},
			{"Говядина толстый край", "1031 ₽/кг"},
			{"Говядина лопатка", "956 ₽/кг"},
			{"Говяжьи рёбрышки", "731 ₽/кг"},
			{"Говядина тазобедренный отруб", "956 ₽/кг"},
			{"Мозговые косточки", "290 ₽/кг"},
			{"Куриное бедро", "268 ₽/кг"},
			{"Куриное крыло", "363 ₽/кг"},
			{"Куриная голень", "306 ₽/кг"},
			{"Филе ЦБ", "458 ₽/кг"},
			{"Окорочок", "293 ₽/кг"},
			{"Курочка БР", "254 ₽/кг"},
			{"Грудка на кости", "395 ₽/кг"},
			{"Голень индейки", "349 ₽/кг"},
			{"Филе грудки индейки", "749 ₽/кг"},
			{"Филе бедра индейки", "756 ₽/кг"},
			{"Утка тушка", "528 ₽/кг"},
			{"Утиные окорочка", "829 ₽/кг"},
			{"Перепёлка", "249 ₽/шт"},
		},
		Footer: "Самовывоз: дополнительная скидка 5%",
	},
	{
		Button: "🍖 Крафт",
		Title:  "🍖 Крафтовое мясное производство",
		Intro:  "Деликатесы, копчёности и мясные изделия собственного производства",
		Items: []CatalogItem{
			{"Окорок Альпийский", "975 ₽/кг"},
			{"Буженина домашняя", "1280 ₽/кг"},
			{"Шея яблочно-имбирная", "1370 ₽/кг"},
			{"Карбонад медовый", "1130 ₽/кг"},
			{"Грудинка цыганская", "890 ₽/кг"},
			{"Орех ветчинный мускат", "940 ₽/кг"},
			{"Курица Голден", "595 ₽/кг"},
			{"Перепёлка", "300 ₽/шт"},
			{"Коппа СВ, вызревание от 180 дней", "370 ₽/50 г"},
			{"Хамон СК, вызревание от 60 дней", "360 ₽/100 г"},
			{"Рулька ВК по-баварски чеснок/перец", "790 ₽/кг"},
			{"Уши по-царски чеснок/хрен", "860 ₽/кг"},
			{"Слайсы кабан", "260 ₽/100 г"},
			{"Слайсы дичи", "290 ₽/100 г"},
		},
		Footer: "Самовывоз: скидка 10%",
	},
	{
		Button: "🔥 Гриль",
		Title:  "🔥 Для сковороды, гриля и мангала",
		Intro:  "Купаты, колбаски и шашлык для дома, дачи и мероприятий",
		Items: []CatalogItem{
			{"Купаты классические свинина", "550 ₽/кг"},
			{"Купаты классические курица", "590 ₽/кг"},
			{"Купаты шашлычные свинина", "570 ₽/кг"},
			{"Колбаски мюнхенские курица", "740 ₽/кг"},
			{"Колбаски чоризо свинина", "730 ₽/кг"},
			{"Шашлык Рождённый в СССР, свинина микс", "460 ₽/кг"},
			{"Шашлык Кавказский, свинина микс", "460 ₽/кг"},
			{"Шашлык Клюква/Киви, свиная шея", "830 ₽/кг"},
			{"Шашлык куриный микс", "430 ₽/кг"},
		},
		Footer: "Можно оформить заказ на нужную дату",
	},
	{
		Button: "🍔 Фаст-фуд",
		Title:  "🍔 Фаст-фуд",
		Intro:  "Готовое рваное мясо для бургеров, шаурмы, сэндвичей, доставки и кафе",
		Items: []CatalogItem{
			{"Рваная куриная грудка", "861 ₽/кг"},
			{"Рваная грудка индейки", "1282 ₽/кг"},
			{"Рваная свинина", "680 ₽/кг"},
			{"Рваная говядина", "1732 ₽/кг"},
		},
		Footer: "Мясо уже приготовлено, порвано и заморожено. Подходит для шаурмы, бургеров, сэндвичей и других блюд.",
	},
}

var broadcasts = []string{
	"Доброе утро друзья! Alex Kitchen и proМясо желает Вам хорошего вкусного дня и аппетитного настроения!",
	"Доброе утро друзья! Alex Kitchen и proМясо желает Вам наивкуснейшего мясного БОМБЯО!",
	"Доброе утро друзья! Alex Kitchen и proМясо желает Вам незабываемых гастрономических приключений!",
	"Доброе утро друзья! Alex Kitchen и proМясо говорит Вам спасибо за то что вы с нами и любите наше мясо!",
	"Доброе утро друзья! Alex Kitchen и proМясо желает Вам хорошего настроения любви и много мяса!",
}

func mainKeyboard() *maxbot.Keyboard {
	kb := &maxbot.Keyboard{}
	row := kb.AddRow()
	row.AddOpenApp("🛒 Открыть магазин", "id503100167323_bot", "shop_v2", 0)
	return kb
}

func receiptKeyboard() *maxbot.Keyboard {
	kb := &maxbot.Keyboard{}
	kb.AddRow().AddMessage("💳 Я оплатил")
	kb.AddRow().AddMessage("🏠 Главное меню")
	return kb
}

func setReceiptWait(chatID int64, wait bool) {
	receiptMu.Lock()
	defer receiptMu.Unlock()
	if wait {
		receiptWait[chatID] = true
	} else {
		delete(receiptWait, chatID)
	}
}

func isReceiptWait(chatID int64) bool {
	receiptMu.Lock()
	defer receiptMu.Unlock()
	return receiptWait[chatID]
}

func hasMessageAttachments(message any) bool {
	v := reflect.ValueOf(message)

	// Диагностика: покажем тип сообщения, чтобы понять как MAX SDK отдаёт фото
	log.Printf("attachment debug: message type=%T value=%#v", message, message)

	return hasAttachmentsValue(v, 0)
}

func hasAttachmentsValue(v reflect.Value, depth int) bool {
	if depth > 8 || !v.IsValid() {
		return false
	}

	if v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return false
		}
		return hasAttachmentsValue(v.Elem(), depth+1)
	}

	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		return v.Len() > 0

	case reflect.Struct:
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			fieldName := strings.ToLower(t.Field(i).Name)
			field := v.Field(i)

			if (strings.Contains(fieldName, "attachment") ||
				strings.Contains(fieldName, "photo") ||
				strings.Contains(fieldName, "media") ||
				strings.Contains(fieldName, "file") ||
				strings.Contains(fieldName, "document")) && hasAttachmentsValue(field, depth+1) {
				return true
			}
		}
	}

	return false
}

func sendReceiptNoticeToAdmins(ctx context.Context, api *maxbot.Api, adminChatIDs []int64, chatID int64, userID int64, userName string, source schemes.Message) {
	text := fmt.Sprintf("💳 Пользователь отправил чек оплаты 300 ₽\n\nКлиент: %s\nUser ID: %d\nChat ID: %d", userName, userID, chatID)

	if len(adminChatIDs) == 0 {
		log.Println("ADMIN_CHAT_ID / ADMIN_CHAT_IDS не указан, чек админу не отправлен")
		return
	}

	for _, adminChatID := range adminChatIDs {
		msg := maxbot.NewMessage().SetChat(adminChatID).SetText(text)
		msg = addMessageMediaFromSource(ctx, api, msg, source)

		if err := api.Messages.Send(ctx, msg); err != nil {
			log.Printf("Ошибка отправки чека админу chat_id=%d: %v", adminChatID, err)
		}
	}
}

func adminMainKeyboard() *maxbot.Keyboard {
	kb := mainKeyboard()
	kb.AddRow().AddMessage("📝 Пост в канал")
	return kb
}

func keyboardForChat(chatID int64, userID int64, adminIDs []int64) *maxbot.Keyboard {
	kb := &maxbot.Keyboard{}

	row := kb.AddRow()
	row.AddOpenApp("🛒 Открыть магазин", "id503100167323_bot", "shop_v2", 0)

	isAdmin := false
	for _, id := range adminIDs {
		if id != 0 && (id == chatID || id == userID) {
			isAdmin = true
			break
		}
	}

	if isAdmin {
		admin := kb.AddRow()
		admin.AddMessage("📝 Пост в канал")
	}

	return kb
}

func catalogKeyboard() *maxbot.Keyboard {
	kb := &maxbot.Keyboard{}
	kb.AddRow().AddMessage("🥩 Свежее мясо").AddMessage("🍖 Крафт")
	kb.AddRow().AddMessage("🔥 Гриль").AddMessage("🍔 Фаст-фуд")
	kb.AddRow().AddMessage("🛒 Сделать заказ").AddMessage("🏠 Главное меню")
	return kb
}

func orderKeyboard() *maxbot.Keyboard {
	kb := &maxbot.Keyboard{}
	kb.AddRow().AddMessage("📋 Каталог").AddMessage("🚚 Доставка")
	kb.AddRow().AddMessage("💬 Администратор").AddMessage("🏠 Главное меню")
	return kb
}

func receiveKeyboard() *maxbot.Keyboard {
	kb := &maxbot.Keyboard{}
	kb.AddRow().AddMessage("Самовывоз").AddMessage("Доставка")
	kb.AddRow().AddMessage("❌ Отменить заказ")
	return kb
}

func cancelKeyboard() *maxbot.Keyboard {
	kb := &maxbot.Keyboard{}
	kb.AddRow().AddMessage("❌ Отменить заказ").AddMessage("🏠 Главное меню")
	return kb
}

func phoneKeyboard() *maxbot.Keyboard {
	kb := &maxbot.Keyboard{}
	row := kb.AddRow()

	// Если в SDK MAX есть метод AddContact / AddRequestContact, он сработает.
	// Если метода нет, останется обычная кнопка и пользователь сможет ввести телефон текстом.
	rowValue := reflect.ValueOf(row)
	for _, methodName := range []string{"AddContact", "AddRequestContact", "AddRequestPhone", "AddRequestContactButton"} {
		method := rowValue.MethodByName(methodName)
		if method.IsValid() && method.Type().NumIn() == 1 && method.Type().In(0).Kind() == reflect.String {
			method.Call([]reflect.Value{reflect.ValueOf("📱 Поделиться контактом")})
			kb.AddRow().AddMessage("✍️ Ввести телефон вручную")
			kb.AddRow().AddMessage("❌ Отменить заказ").AddMessage("🏠 Главное меню")
			return kb
		}
	}

	row.AddMessage("📱 Поделиться контактом")
	kb.AddRow().AddMessage("✍️ Ввести телефон вручную")
	kb.AddRow().AddMessage("❌ Отменить заказ").AddMessage("🏠 Главное меню")
	return kb
}

func priceBotLink() string {
	for _, name := range []string{"PRICE_BOT_URL", "BOT_LINK", "BOT_URL"} {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return "https://max.ru/id503100167323_bot"
}

func addLinkButton(row interface{}, text string, link string) bool {
	rowValue := reflect.ValueOf(row)
	for _, methodName := range []string{"AddLink", "AddURL", "AddUrl", "AddLinkButton", "AddURLButton", "AddUrlButton"} {
		method := rowValue.MethodByName(methodName)
		if !method.IsValid() {
			continue
		}

		switch method.Type().NumIn() {
		case 2:
			if method.Type().In(0).Kind() == reflect.String && method.Type().In(1).Kind() == reflect.String {
				method.Call([]reflect.Value{reflect.ValueOf(text), reflect.ValueOf(link)})
				return true
			}
		case 3:
			if method.Type().In(0).Kind() == reflect.String && method.Type().In(2).Kind() == reflect.String {
				style := reflect.Zero(method.Type().In(1))
				method.Call([]reflect.Value{reflect.ValueOf(text), style, reflect.ValueOf(link)})
				return true
			}
		}
	}
	return false
}

func commentsLink(postID string) string {
	base := strings.TrimSpace(os.Getenv("COMMENTS_APP_URL"))
	if base == "" {
		base = strings.TrimSpace(os.Getenv("COMMENTS_BASE_URL"))
	}
	if base == "" {
		base = "http://178.154.210.240:8081/comments"
	}

	base = strings.TrimRight(base, "/")
	if !strings.HasSuffix(base, "/comments") {
		base += "/comments"
	}

	return base + "?post=" + postID
}

func priceButtonKeyboard(priceLink string, discussionLink string) *maxbot.Keyboard {
	kb := &maxbot.Keyboard{}

	// Каталог сразу открывает магазин в Mini App
	row1 := kb.AddRow()
	row1.AddOpenApp("🛒 Наш магазин", "id503100167323_bot", "shop_v2", 243857683)

	if strings.ToLower(strings.TrimSpace(os.Getenv("COMMENTS_ENABLED"))) != "false" {
		row2 := kb.AddRow()
		row2.AddOpenApp("💬 Обсуждение", "id503100167323_bot", strings.TrimPrefix(discussionLink, "APP:"), 0)
	}

	return kb
}

func sendPricePostToChannel(ctx context.Context, api *maxbot.Api, chatID int64, text string, sourceMessage ...schemes.Message) bool {
	link := priceBotLink()
	text = strings.TrimSpace(text)

	postID := fmt.Sprintf("ak-%d", time.Now().UnixNano())
	discussionLink := "APP:" + postID

	msg := maxbot.NewMessage().SetChat(chatID).SetText(text).AddKeyboard(priceButtonKeyboard(link, discussionLink))

	if len(sourceMessage) > 0 {
		msg = addMessageMediaFromSource(ctx, api, msg, sourceMessage[0])
	}

	if err := sendMessageWithAttachmentRetry(ctx, api, msg); err != nil {
		log.Printf("Ошибка публикации поста в канал chat_id=%d: %v", chatID, err)
		return false
	}

	log.Printf("price post sent to public chat_id=%d post_id=%s comments=%s", chatID, postID, discussionLink)
	return true
}

// sendMessageWithAttachmentRetry повторяет отправку, если MAX ещё обрабатывает вложение.
// Ошибку attachment.not.ready MAX возвращает, когда видео/медиа ещё не готово.
func sendMessageWithAttachmentRetry(ctx context.Context, api *maxbot.Api, msg *maxbot.Message) error {
	delay := 2 * time.Second
	const maxAttempts = 8

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		_, err := api.Messages.Send(ctx, msg)
		if err == nil {
			if attempt > 1 {
				log.Printf("Пост успешно опубликован после ожидания обработки вложения, попытка=%d", attempt)
			}
			return nil
		}

		// Повторяем только эту конкретную ошибку MAX. Остальные ошибки
		// (права, неверный канал, ограничения и т.п.) сразу возвращаем вызывающему коду.
		if !strings.Contains(strings.ToLower(err.Error()), "attachment.not.ready") {
			return err
		}

		if attempt == maxAttempts {
			return err
		}

		log.Printf("Вложение ещё обрабатывается MAX, попытка=%d/%d; следующая попытка через %s: %v", attempt, maxAttempts, delay, err)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return ctx.Err()
		case <-timer.C:
		}

		delay *= 2
		if delay > 15*time.Second {
			delay = 15 * time.Second
		}
	}

	return fmt.Errorf("не удалось отправить сообщение после %d попыток", maxAttempts)
}

func addMessageMediaFromSource(ctx context.Context, api *maxbot.Api, msg *maxbot.Message, source schemes.Message) *maxbot.Message {
	for _, a := range source.Body.Attachments {
		switch att := a.(type) {
		case *schemes.PhotoAttachment:
			photoURL := strings.TrimSpace(att.Payload.Url)
			token := strings.TrimSpace(att.Payload.Token)

			if photoURL != "" {
				uploaded, err := api.Uploads.UploadPhotoFromUrl(ctx, photoURL)
				if err != nil {
					log.Printf("receipt media: photo upload from url failed: %v", err)
				} else if uploaded != nil && len(uploaded.Photos) > 0 {
					msg = msg.AddPhoto(uploaded)
					log.Printf("receipt media: photo attached via upload from url")
					continue
				} else {
					log.Printf("receipt media: photo upload from url returned empty: %#v", uploaded)
				}
			}

			if token != "" {
				msg = addMediaByToken(msg, []string{"AddPhotoByToken", "AddPhoto"}, token)
				log.Printf("receipt media: photo attached via token fallback")
				continue
			}

			log.Printf("receipt media: photo has no url/token payload=%#v", att.Payload)

		case *schemes.VideoAttachment:
			videoURL := strings.TrimSpace(att.Payload.Url)
			if videoURL == "" {
				log.Printf("post media: video url empty payload=%#v", att.Payload)
				continue
			}

			uploaded, err := api.Uploads.UploadMediaFromUrl(ctx, schemes.VIDEO, videoURL)
			if err != nil {
				log.Printf("post media: video upload from url failed: %v", err)
				continue
			}
			if uploaded == nil || strings.TrimSpace(uploaded.Token) == "" {
				log.Printf("post media: video uploaded info empty: %#v", uploaded)
				continue
			}

			msg = msg.AddVideo(uploaded)
			log.Printf("post media: video attached via upload token=%s", uploaded.Token)

		default:
			log.Printf("post media: unsupported attachment type %T", a)
		}
	}
	return msg
}

func addMediaByToken(msg *maxbot.Message, methodNames []string, token string) *maxbot.Message {
	msgValue := reflect.ValueOf(msg)
	for _, methodName := range methodNames {
		method := msgValue.MethodByName(methodName)
		if !method.IsValid() || method.Type().NumIn() != 1 || method.Type().In(0).Kind() != reflect.String {
			continue
		}

		out := method.Call([]reflect.Value{reflect.ValueOf(token)})
		if len(out) == 1 {
			if updated, ok := out[0].Interface().(*maxbot.Message); ok && updated != nil {
				return updated
			}
		}

		return msg
	}

	log.Printf("post media: no suitable method for token media, methods=%v", methodNames)
	return msg
}

func send(ctx context.Context, api *maxbot.Api, chatID int64, text string, kb *maxbot.Keyboard) {
	msg := maxbot.NewMessage().SetChat(chatID).SetText(text)
	if kb != nil {
		msg = msg.AddKeyboard(kb)
	}
	if err := api.Messages.Send(ctx, msg); err != nil {
		log.Printf("Ошибка отправки сообщения в chat_id=%d: %v", chatID, err)
	}
}

// sendPrivateToUser отправляет сообщение лично пользователю.
// Важно: при вступлении нового пользователя в общий чат НЕ отправляем приветствие в chat_id группы,
// чтобы его не увидели остальные подписчики.
func sendPrivateToUser(ctx context.Context, api *maxbot.Api, userID int64, text string, kb *maxbot.Keyboard) bool {
	if userID == 0 {
		log.Println("Не удалось отправить личное приветствие: user_id пустой")
		return false
	}

	msg := maxbot.NewMessage().SetText(text)

	// В разных версиях SDK метод адресации пользователя мог называться по-разному.
	// Поэтому пробуем несколько вариантов через reflection, чтобы код был устойчивее к версии SDK.
	msgValue := reflect.ValueOf(msg)
	methodNames := []string{
		"SetUser",
		"SetUserID",
		"SetUserId",
		"SetRecipientUser",
		"SetRecipientUserID",
		"SetRecipientUserId",
	}

	for _, methodName := range methodNames {
		method := msgValue.MethodByName(methodName)
		if !method.IsValid() || method.Type().NumIn() != 1 {
			continue
		}

		argType := method.Type().In(0)
		var result []reflect.Value
		switch argType.Kind() {
		case reflect.Int64:
			result = method.Call([]reflect.Value{reflect.ValueOf(userID)})
		case reflect.Int, reflect.Int32:
			result = method.Call([]reflect.Value{reflect.ValueOf(userID).Convert(argType)})
		default:
			continue
		}

		// Если метод вернул обновленный *Message — используем его.
		if len(result) > 0 && !result[0].IsNil() {
			if updatedMsg, ok := result[0].Interface().(*maxbot.Message); ok {
				msg = updatedMsg
			}
		}

		if kb != nil {
			msg = msg.AddKeyboard(kb)
		}

		if err := api.Messages.Send(ctx, msg); err != nil {
			log.Printf("Ошибка личной отправки user_id=%d через %s: %v", userID, methodName, err)
			return false
		}

		log.Printf("Личное приветствие отправлено user_id=%d через %s", userID, methodName)
		return true
	}

	// Запасной безопасный вариант: НЕ отправляем в общий чат.
	// Если в SDK нет метода отправки по user_id, лучше ничего не отправить, чем показать приветствие всем.
	log.Printf("В SDK не найден метод отправки личного сообщения пользователю user_id=%d. В общий чат приветствие не отправляю.", userID)
	return false
}

func sendToAdmins(ctx context.Context, api *maxbot.Api, adminChatIDs []int64, text string) {
	if len(adminChatIDs) == 0 {
		log.Println("ADMIN_CHAT_ID / ADMIN_CHAT_IDS не указан, сообщение админу не отправлено")
		return
	}
	for _, adminChatID := range adminChatIDs {
		send(ctx, api, adminChatID, text, nil)
	}
}

func menuText() string {
	return `🥩 Добро пожаловать в Alex Kitchen & proМясо!

Открывайте мини-приложение кнопкой ниже 👇

Внутри:
• каталог продукции
• мясные деликатесы
• фермерское мясо
• полуфабрикаты
• доставка
• оформление заказа

Также под постами в канале доступны обсуждения 💬`
}

func welcomeNewSubscriberText(name string) string {
	name = strings.TrimSpace(name)

	if name == "" {
		name = "Добро пожаловать"
	} else {
		name = name + ", добро пожаловать"
	}

	return fmt.Sprintf(`%s в Alex Kitchen / proМясо.

Я Alex Kitchen — ваш проводник в мир свежего мяса, крафтовых деликатесов, шашлыков, гриля и готовых решений для фаст-фуда.

Здесь вас ждёт гастрономическое удовольствие:
— свежие поставки
— мясо для дома, кафе и доставки
— крафтовые мясные изделия
— шашлыки, купаты и гриль
— продукция для бургеров, шаурмы и сэндвичей

Откройте каталог и выберите то, что нужно. Заказ можно оформить прямо через бота.`, name)
}

func catalogMenuText() string {
	return `📋 Каталог Alex Kitchen

Выберите нужный раздел:

🥩 Свежее мясо — свинина, говядина, курица, индейка, утка
🍖 Крафт — буженина, карбонад, грудинка, деликатесы
🔥 Гриль — купаты, колбаски, шашлыки
🍔 Фаст-фуд — рваное мясо для бургеров, шаурмы, сэндвичей и доставки

Для заказа нажмите «🛒 Сделать заказ».`
}

func sectionText(section CatalogSection) string {
	var b strings.Builder
	b.WriteString(section.Title)
	b.WriteString("\n\n")
	if section.Intro != "" {
		b.WriteString(section.Intro)
		b.WriteString("\n\n")
	}
	for _, item := range section.Items {
		b.WriteString("— ")
		b.WriteString(item.Name)
		b.WriteString(" — ")
		b.WriteString(item.Price)
		b.WriteString("\n")
	}
	if section.Footer != "" {
		b.WriteString("\n")
		b.WriteString(section.Footer)
	}
	b.WriteString("\n\nДля заказа нажмите «🛒 Сделать заказ».")
	return b.String()
}

func orderStartText() string {
	return `🛒 Оформление заказа

Сейчас быстро соберём заявку по шагам.

Шаг 1 из 5.
Напишите ваше имя.`
}

func phoneRequestText() string {
	return `Шаг 5 из 5.
Оставьте телефон для связи.

Можно нажать кнопку «📱 Поделиться контактом», чтобы не вводить номер вручную.

Если кнопка не передаст контакт автоматически — просто напишите номер сообщением.`
}

func deliveryText() string {
	return `🚚 Доставка и самовывоз

График работы: с 11:00 до 19:00.

Можно оформить:
— самовывоз
— доставку по согласованию с администратором

Для оформления заказа нажмите «🛒 Сделать заказ».`
}

func adminText() string {
	return `💬 Связь с администратором

Напишите ваш вопрос следующим сообщением.
Администратор получит его и свяжется с вами.`
}

func findSectionByButton(text string) *CatalogSection {
	for i := range catalog {
		if catalog[i].Button == text {
			return &catalog[i]
		}
	}
	return nil
}

func newOrderID(chatID int64) string {
	now := time.Now()
	return fmt.Sprintf("AK-%s-%d", now.Format("20060102-150405"), chatID)
}

func startOrder(chatID int64) {
	ordersMu.Lock()
	defer ordersMu.Unlock()
	orders[chatID] = &OrderDraft{ID: newOrderID(chatID), Step: "name", UpdatedAt: time.Now()}
}

func cancelOrder(chatID int64) {
	ordersMu.Lock()
	defer ordersMu.Unlock()
	delete(orders, chatID)
}

func getOrder(chatID int64) (*OrderDraft, bool) {
	ordersMu.Lock()
	defer ordersMu.Unlock()
	order, ok := orders[chatID]
	return order, ok
}

func saveOrder(chatID int64, order *OrderDraft) {
	ordersMu.Lock()
	defer ordersMu.Unlock()
	order.UpdatedAt = time.Now()
	orders[chatID] = order
}

func processOrderContact(ctx context.Context, api *maxbot.Api, adminChatIDs []int64, chatID int64, userID int64, userName string, phone string) bool {
	order, ok := getOrder(chatID)
	if !ok || order.Step != "phone" || strings.TrimSpace(phone) == "" {
		return false
	}

	order.Phone = strings.TrimSpace(phone)
	adminMessage := formatOrderForAdmin(order, userID, userName, chatID)
	sendToAdmins(ctx, api, adminChatIDs, adminMessage)
	cancelOrder(chatID)

	send(ctx, api, chatID, "Спасибо! Заявка передана администратору.\n\nДля подтверждения заказа оплатите предоплату 300 ₽ по QR-коду в заказе, затем нажмите кнопку «💳 Я оплатил» и прикрепите чек.", receiptKeyboard())
	return true
}

func processOrderStep(ctx context.Context, api *maxbot.Api, adminChatIDs []int64, chatID int64, userID int64, userName string, text string) bool {
	order, ok := getOrder(chatID)
	if !ok {
		return false
	}

	if text == "❌ Отменить заказ" || strings.EqualFold(text, "отмена") {
		cancelOrder(chatID)
		send(ctx, api, chatID, "Заказ отменён. Вы вернулись в главное меню.", mainKeyboard())
		return true
	}

	if text == "🏠 Главное меню" {
		cancelOrder(chatID)
		send(ctx, api, chatID, menuText(), keyboardForChat(chatID, userID, adminChatIDs))
		return true
	}

	switch order.Step {
	case "name":
		order.Name = text
		order.Step = "products"
		saveOrder(chatID, order)
		send(ctx, api, chatID, "Шаг 2 из 5.\nНапишите, что нужно заказать и в каком количестве.\n\nНапример: свиная шея 3 кг, купаты 2 кг.", cancelKeyboard())
		return true

	case "products":
		order.Products = text
		order.Step = "receive"
		saveOrder(chatID, order)
		send(ctx, api, chatID, "Шаг 3 из 5.\nВыберите способ получения.", receiveKeyboard())
		return true

	case "receive":
		order.Receive = text
		order.Step = "comment"
		saveOrder(chatID, order)
		send(ctx, api, chatID, "Шаг 4 из 5.\nНапишите комментарий к заказу.\n\nНапример: заберу сегодня после 17:00.\nЕсли комментария нет — напишите «нет».", cancelKeyboard())
		return true

	case "comment":
		order.Comment = text
		order.Step = "phone"
		saveOrder(chatID, order)
		send(ctx, api, chatID, phoneRequestText(), phoneKeyboard())
		return true

	case "phone":
		if text == "📱 Поделиться контактом" {
			send(ctx, api, chatID, "Нажмите системную кнопку отправки контакта, если она появилась. Если нет — просто напишите номер телефона сообщением.", phoneKeyboard())
			return true
		}

		if text == "✍️ Ввести телефон вручную" {
			send(ctx, api, chatID, "Напишите номер телефона сообщением.", cancelKeyboard())
			return true
		}

		order.Phone = text
		adminMessage := formatOrderForAdmin(order, userID, userName, chatID)
		sendToAdmins(ctx, api, adminChatIDs, adminMessage)
		cancelOrder(chatID)
		send(ctx, api, chatID, "Спасибо! Заявка передана администратору.\n\nДля подтверждения заказа оплатите предоплату 300 ₽ по QR-коду в заказе, затем нажмите кнопку «💳 Я оплатил» и прикрепите чек.", receiptKeyboard())
		return true
	}

	return false
}

func formatOrderForAdmin(order *OrderDraft, userID int64, userName string, chatID int64) string {
	return fmt.Sprintf(`🛒 Новая заявка из MAX

Номер заявки: %s
Клиент: %s
User ID: %d
Chat ID: %d

Имя: %s
Телефон: %s
Заказ: %s
Получение: %s
Комментарий: %s`, order.ID, userName, userID, chatID, order.Name, order.Phone, order.Products, order.Receive, order.Comment)
}

func handleOrderStatusCommand(ctx context.Context, api *maxbot.Api, adminChatIDs []int64, adminChatID int64, adminUserID int64, text string) bool {
	parts := strings.Split(text, "|")
	if len(parts) != 3 {
		return false
	}

	status := strings.TrimSpace(parts[0])
	clientUserID, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
	if err != nil || clientUserID == 0 {
		send(ctx, api, adminChatID, "Не смог определить клиента для статуса заказа.", keyboardForChat(adminChatID, adminUserID, adminChatIDs))
		return true
	}
	orderID := strings.TrimSpace(parts[2])

	var clientText string
	switch status {
	case "✅ Заказ взят":
		clientText = "✅ Заказ подтверждён\n\nЗаказ № " + orderID + "\n\nМы начали сборку вашего заказа.\n\nСпасибо, что выбрали Alex Kitchen 🥩"
	case "🥩 Заказ собран":
		clientText = "🥩 Заказ собран\n\nЗаказ № " + orderID + "\n\nВаш заказ полностью готов.\n\nС вами свяжутся для согласования доставки."
	case "🚚 Заказ в доставке":
		clientText = "🚚 Заказ в доставке\n\nЗаказ № " + orderID + "\n\nВаш заказ передан в доставку. Ожидайте курьера."
	case "❌ Заказ отменён":
		clientText = "❌ Заказ отменён\n\nЗаказ № " + orderID + "\n\nДля уточнения деталей напишите администратору."
	default:
		return false
	}

	if sendPrivateToUser(ctx, api, clientUserID, clientText, mainKeyboard()) {
		send(ctx, api, adminChatID, "Готово. Клиенту отправлен статус: "+status, keyboardForChat(adminChatID, adminUserID, adminChatIDs))
	} else {
		send(ctx, api, adminChatID, "Не получилось отправить статус клиенту.", keyboardForChat(adminChatID, adminUserID, adminChatIDs))
	}
	return true
}

func looksLikeOrder(text string) bool {
	lower := strings.ToLower(text)
	words := []string{
		"заказ", "телефон", "+7", "доставка", "самовывоз", "кг", "килограмм",
		"свинина", "говядина", "курица", "индейка", "купаты", "шашлык",
		"шея", "грудинка", "карбонад", "рваная", "филе", "окорок", "лопатка",
	}
	for _, w := range words {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

func extractContactPhone(message any) string {
	return findStringByFieldName(reflect.ValueOf(message), map[string]bool{
		"Phone":       true,
		"PhoneNumber": true,
		"Telephone":   true,
		"MobilePhone": true,
	}, 0)
}

func findStringByFieldName(v reflect.Value, names map[string]bool, depth int) string {
	if depth > 6 || !v.IsValid() {
		return ""
	}

	if v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return ""
		}
		return findStringByFieldName(v.Elem(), names, depth+1)
	}

	switch v.Kind() {
	case reflect.Struct:
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			field := t.Field(i)
			value := v.Field(i)

			if names[field.Name] && value.Kind() == reflect.String {
				phone := strings.TrimSpace(value.String())
				if phone != "" {
					return phone
				}
			}

			if result := findStringByFieldName(value, names, depth+1); result != "" {
				return result
			}
		}

	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if result := findStringByFieldName(v.Index(i), names, depth+1); result != "" {
				return result
			}
		}

	case reflect.Map:
		for _, key := range v.MapKeys() {
			if key.Kind() == reflect.String && names[key.String()] {
				value := v.MapIndex(key)
				if value.Kind() == reflect.String {
					phone := strings.TrimSpace(value.String())
					if phone != "" {
						return phone
					}
				}
			}
			if result := findStringByFieldName(v.MapIndex(key), names, depth+1); result != "" {
				return result
			}
		}
	}

	return ""
}

func extractInt64ByFieldName(obj any, fieldNames map[string]bool) int64 {
	return findInt64ByFieldName(reflect.ValueOf(obj), fieldNames, 0)
}

func findInt64ByFieldName(v reflect.Value, names map[string]bool, depth int) int64 {
	if depth > 6 || !v.IsValid() {
		return 0
	}

	if v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return 0
		}
		return findInt64ByFieldName(v.Elem(), names, depth+1)
	}

	switch v.Kind() {
	case reflect.Struct:
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			field := t.Field(i)
			value := v.Field(i)

			if names[field.Name] {
				switch value.Kind() {
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					return value.Int()
				case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
					return int64(value.Uint())
				}
			}

			if result := findInt64ByFieldName(value, names, depth+1); result != 0 {
				return result
			}
		}

	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if result := findInt64ByFieldName(v.Index(i), names, depth+1); result != 0 {
				return result
			}
		}

	case reflect.Map:
		for _, key := range v.MapKeys() {
			if key.Kind() == reflect.String && names[key.String()] {
				value := v.MapIndex(key)
				switch value.Kind() {
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					return value.Int()
				case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
					return int64(value.Uint())
				}
			}
			if result := findInt64ByFieldName(v.MapIndex(key), names, depth+1); result != 0 {
				return result
			}
		}
	}

	return 0
}

func extractStringByFieldName(obj any, fieldNames map[string]bool) string {
	return findStringByFieldName(reflect.ValueOf(obj), fieldNames, 0)
}

func isAdminChat(chatID int64, userID int64, adminChatIDs []int64) bool {
	for _, adminChatID := range adminChatIDs {
		if adminChatID != 0 && (adminChatID == chatID || adminChatID == userID) {
			return true
		}
	}
	return false
}

func startAdminPost(chatID int64) {
	adminPostMu.Lock()
	defer adminPostMu.Unlock()
	adminPosts[chatID] = true
}

func cancelAdminPost(chatID int64) {
	adminPostMu.Lock()
	defer adminPostMu.Unlock()
	delete(adminPosts, chatID)
}

func hasAdminPost(chatID int64) bool {
	adminPostMu.Lock()
	defer adminPostMu.Unlock()
	return adminPosts[chatID]
}

func adminPostInstructionText() string {
	return `📝 Пост в канал

Отправьте следующим сообщением текст поста.

Бот опубликует его в канал сразу с кнопками «🛒 Наш магазин» и «💬 Обсуждение».

Чтобы отменить — напишите «отмена».`
}

func parseEnvInt64(name string) int64 {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return 0
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		log.Printf("Не удалось разобрать %s=%s: %v", name, value, err)
		return 0
	}
	return id
}

func parseAdminIDs() []int64 {
	idsMap := map[int64]bool{}
	var ids []int64

	add := func(id int64) {
		if id != 0 && !idsMap[id] {
			idsMap[id] = true
			ids = append(ids, id)
		}
	}

	add(parseEnvInt64("ADMIN_CHAT_ID"))

	value := strings.TrimSpace(os.Getenv("ADMIN_CHAT_IDS"))
	if value != "" {
		parts := strings.Split(value, ",")
		for _, part := range parts {
			id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
			if err != nil {
				log.Printf("Не удалось разобрать ADMIN_CHAT_IDS: %s", part)
				continue
			}
			add(id)
		}
	}

	return ids
}

func startDailyBroadcast(ctx context.Context, api *maxbot.Api, publicChatID int64) {
	// Отдельный переключатель отключает только автоматические публикации.
	// Ручные посты администраторов и остальные функции бота продолжают работать.
	broadcastEnabled := strings.ToLower(strings.TrimSpace(os.Getenv("BROADCAST_ENABLED")))
	if broadcastEnabled == "false" || broadcastEnabled == "0" || broadcastEnabled == "no" || broadcastEnabled == "off" {
		log.Println("Ежедневная рассылка отключена через BROADCAST_ENABLED")
		return
	}

	if publicChatID == 0 {
		log.Println("PUBLIC_CHAT_ID не указан — ежедневная рассылка отключена")
		return
	}

	hour := 10
	minute := 0
	stateFile := "/data/broadcast-last-sent-date"

	if v := os.Getenv("BROADCAST_HOUR"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed >= 0 && parsed <= 23 {
			hour = parsed
		}
	}

	if v := os.Getenv("BROADCAST_MINUTE"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed >= 0 && parsed <= 59 {
			minute = parsed
		}
	}

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		lastSentDate := loadLastBroadcastDate(stateFile)
		log.Printf("Последняя публикация: %s", lastSentDate)

		for {
			select {
			case <-ctx.Done():
				return

			case <-ticker.C:
				now := time.Now()

				if now.Hour() != hour || now.Minute() != minute {
					continue
				}

				date := now.Format("2006-01-02")

				if lastSentDate != "" {
					lastSent, err := time.ParseInLocation(
						"2006-01-02",
						lastSentDate,
						now.Location(),
					)

					if err == nil && now.Sub(lastSent) < 48*time.Hour {
						continue
					}
				}

				index := now.YearDay() % len(broadcasts)

				if sendPricePostToChannel(ctx, api, publicChatID, broadcasts[index]) {
					if err := saveLastBroadcastDate(stateFile, date); err != nil {
						log.Printf("Ошибка сохранения даты публикации: %v", err)
						continue
					}

					lastSentDate = date
					log.Printf("Пост отправлен, следующая публикация не раньше чем через 48 часов")
				}
			}
		}
	}()

	log.Printf("Рассылка включена: %02d:%02d, интервал 48 часов, chat_id=%d", hour, minute, publicChatID)
}

func loadLastBroadcastDate(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func saveLastBroadcastDate(path, date string) error {
	tmp := path + ".tmp"

	if err := os.WriteFile(tmp, []byte(date), 0644); err != nil {
		return err
	}

	return os.Rename(tmp, path)
}

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println(".env не найден, пробуем переменные системы")
	}

	token := strings.TrimSpace(os.Getenv("BOT_TOKEN"))
	if token == "" {
		log.Fatal("BOT_TOKEN не указан. Добавьте его в .env")
	}

	adminChatIDs := parseAdminIDs()
	publicChatID := parseEnvInt64("PUBLIC_CHAT_ID")

	api, err := maxbot.New(token, maxbot.WithApiTimeout(20*time.Second))
	if err != nil {
		log.Fatalf("Ошибка создания клиента MAX: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	info, err := api.Bots.GetBot(ctx)
	fmt.Printf("Bot info: %#v\n", info)
	fmt.Printf("Bot info error: %#v\n", err)

	startDailyBroadcast(ctx, api, publicChatID)

	fmt.Println("Alex Kitchen Go bot started")
	fmt.Printf("Admins: %v\n", adminChatIDs)
	fmt.Printf("Public chat: %d\n", publicChatID)

	for upd := range api.GetUpdates(ctx) {
		switch u := upd.(type) {

		case *schemes.BotStartedUpdate:
			chatID := u.ChatId
			userID := extractInt64ByFieldName(u, map[string]bool{
				"UserId": true,
				"UserID": true,
			})
			log.Printf("bot_started chat_id=%d user_id=%d", chatID, userID)
			send(ctx, api, chatID, menuText(), keyboardForChat(chatID, userID, adminChatIDs))

		case *schemes.UserAddedToChatUpdate:
			// Новый пользователь добавлен в чат/паблик.
			// Приветствие отправляем только лично пользователю, НЕ в общий чат.
			userID := extractInt64ByFieldName(u, map[string]bool{
				"UserId": true,
				"UserID": true,
			})
			userName := extractStringByFieldName(u, map[string]bool{
				"Name":      true,
				"FirstName": true,
				"Username":  true,
			})

			log.Printf("user_added_to_chat user_id=%d name=%q", userID, userName)
			sendPrivateToUser(ctx, api, userID, welcomeNewSubscriberText(userName), mainKeyboard())

		case *schemes.MessageCreatedUpdate:
			chatID := u.Message.Recipient.ChatId
			text := strings.TrimSpace(u.GetText())
			userName := u.Message.Sender.Name
			userID := u.Message.Sender.UserId

			log.Printf("message chat_id=%d user_id=%d text=%q", chatID, userID, text)

			// Не обрабатываем сообщения из публичного канала как заявки.
			// Иначе нажатие обычной кнопки или пост из канала улетает админу как "Новое сообщение из MAX".
			if publicChatID != 0 && chatID == publicChatID {
				continue
			}

			if text == "💳 Я оплатил" || strings.EqualFold(text, "я оплатил") || strings.EqualFold(text, "оплатил") {
				setReceiptWait(chatID, true)
				send(ctx, api, chatID, "Хорошо 👍\n\nПрикрепите сюда фото или файл чека оплаты 300 ₽. После отправки чек автоматически уйдёт администраторам.", receiptKeyboard())
				continue
			}

			if len(u.Message.Body.Attachments) > 0 || len(u.Message.Body.RawAttachments) > 0 || hasMessageAttachments(u.Message) {
				log.Printf("attachment detected: chat_id=%d user_id=%d attachments=%d raw=%d", chatID, userID, len(u.Message.Body.Attachments), len(u.Message.Body.RawAttachments))

				// Картинку/файл считаем чеком ТОЛЬКО если этот пользователь
				// перед этим нажал «Я оплатил».
				if isReceiptWait(chatID) {
					sendReceiptNoticeToAdmins(ctx, api, adminChatIDs, chatID, userID, userName, u.Message)
					setReceiptWait(chatID, false)

					send(ctx, api, chatID,
						"✅ Чек получен\n\n"+
							"Предоплата отправлена администратору на проверку.\n\n"+
							"После проверки мы подтвердим заказ.",
						keyboardForChat(chatID, userID, adminChatIDs),
					)
					continue
				}

				// Обычные фотографии и файлы не считаем оплатой.
				log.Printf("attachment ignored as receipt: chat_id=%d user_id=%d receipt_wait=false", chatID, userID)
			}

			if phone := extractContactPhone(u.Message); phone != "" {
				log.Printf("contact received chat_id=%d user_id=%d phone=%s", chatID, userID, phone)
				if processOrderContact(ctx, api, adminChatIDs, chatID, userID, userName, phone) {
					continue
				}
			}

			if isAdminChat(chatID, userID, adminChatIDs) && hasAdminPost(chatID) {
				if strings.EqualFold(text, "отмена") || text == "❌ Отменить заказ" || text == "🏠 Главное меню" {
					cancelAdminPost(chatID)
					send(ctx, api, chatID, "Публикация отменена.", keyboardForChat(chatID, userID, adminChatIDs))
					continue
				}

				if publicChatID == 0 {
					send(ctx, api, chatID, "PUBLIC_CHAT_ID не указан в .env — не могу опубликовать пост.", keyboardForChat(chatID, userID, adminChatIDs))
					continue
				}

				if sendPricePostToChannel(ctx, api, publicChatID, text, u.Message) {
					cancelAdminPost(chatID)
					send(ctx, api, chatID, "Готово. Пост опубликован в канал с кнопками «🛒 Наш магазин» и «💬 Обсуждение».", keyboardForChat(chatID, userID, adminChatIDs))
				} else {
					send(ctx, api, chatID, "Не получилось опубликовать пост. Проверьте логи и попробуйте ещё раз.", keyboardForChat(chatID, userID, adminChatIDs))
				}
				continue
			}

			if text == "" {
				continue
			}

			if isAdminChat(chatID, userID, adminChatIDs) && handleOrderStatusCommand(ctx, api, adminChatIDs, chatID, userID, text) {
				continue
			}

			if processOrderStep(ctx, api, adminChatIDs, chatID, userID, userName, text) {
				continue
			}

			switch text {
			case "/myid":
				if userID != 0 {
					sendPrivateToUser(ctx, api, userID, fmt.Sprintf("MAX ID: %d", userID), nil)
				}
				continue
			case "/start", "старт", "Старт", "Начать", "🏠 Главное меню":
				cancelOrder(chatID)
				send(ctx, api, chatID, menuText(), keyboardForChat(chatID, userID, adminChatIDs))

			case "📋 Каталог", "Каталог", "каталог", "меню", "Меню":
				send(ctx, api, chatID, "Чтобы посмотреть товары и оформить заказ — откройте магазин ниже 👇", keyboardForChat(chatID, userID, adminChatIDs))

			case "🛒 Сделать заказ", "🛒 Заказ", "Заказ", "заказ":
				cancelOrder(chatID)
				send(ctx, api, chatID, "Заказ теперь оформляется через mini-app. Откройте магазин ниже 👇", keyboardForChat(chatID, userID, adminChatIDs))

			case "📝 Пост в канал", "пост", "Пост", "пост в канал", "Пост в канал":
				if !isAdminChat(chatID, userID, adminChatIDs) {
					send(ctx, api, chatID, "Эта команда доступна только администратору.", mainKeyboard())
					continue
				}
				cancelOrder(chatID)
				startAdminPost(chatID)
				send(ctx, api, chatID, adminPostInstructionText(), cancelKeyboard())

			case "🚚 Доставка", "Доставка", "доставка":
				send(ctx, api, chatID, "Информация о товарах, доставке и заказе доступна в магазине 👇", keyboardForChat(chatID, userID, adminChatIDs))

			case "💬 Администратор", "💬 Связь", "Связь", "админ", "Админ":
				send(ctx, api, chatID, "Сообщение администратору можно написать прямо сюда. Для заказа откройте магазин 👇", keyboardForChat(chatID, userID, adminChatIDs))

			case "❌ Отменить заказ":
				cancelOrder(chatID)
				send(ctx, api, chatID, "Заказ отменён. Для нового заказа откройте магазин 👇", keyboardForChat(chatID, userID, adminChatIDs))

			default:
				if section := findSectionByButton(text); section != nil {
					send(ctx, api, chatID, sectionText(*section), catalogKeyboard())
					continue
				}

				send(ctx, api, chatID, "Здравствуйте! 👋\n\nЧтобы посмотреть каталог и оформить заказ — откройте магазин ниже 👇", keyboardForChat(chatID, userID, adminChatIDs))
			}

		case *schemes.MessageEditedUpdate:
			log.Printf("message_edited")
			continue

		case *schemes.MessageRemovedUpdate:
			log.Printf("message_removed")
			continue

		default:
			log.Printf("unknown update type: %T", upd)
		}
	}
}
