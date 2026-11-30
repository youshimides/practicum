package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Lot struct {
	ID       int
	Title    string
	Image    string
	Price    int
	Winner   string
	EndsAt   time.Time
	IsClosed bool
}

var (
	mu     sync.Mutex
	lots   = make(map[int]*Lot)
	nextID = 1
)

func saveToFile() {
	var text string
	for _, lot := range lots {
		img := lot.Image
		if img == "" {
			img = "-"
		}
		line := fmt.Sprintf("%d|%s|%s|%d|%s|%t\n",
			lot.ID, lot.Title, img, lot.Price, lot.Winner, lot.IsClosed)
		text += line
	}
	os.WriteFile("lots.txt", []byte(text), 0644)
}

func loadFromFile() {
	data, err := os.ReadFile("lots.txt")
	if err != nil {
		return
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		cleanLine := strings.ReplaceAll(line, "|", " ")

		var id, price int
		var title, img, winner string
		var isClosed bool

		_, err := fmt.Sscanf(cleanLine, "%d %s %s %d %s %t", &id, &title, &img, &price, &winner, &isClosed)
		if err != nil {
			continue
		}

		if img == "-" {
			img = ""
		}

		endTime := time.Now().Add(60 * time.Second)
		if isClosed {
			endTime = time.Now()
		}

		lots[id] = &Lot{
			ID:       id,
			Title:    title,
			Image:    img,
			Price:    price,
			Winner:   winner,
			EndsAt:   endTime,
			IsClosed: isClosed,
		}

		if id >= nextID {
			nextID = id + 1
		}
	}
}

const page = `
<!DOCTYPE html>
<html lang="ru">
<head>
	<meta charset="UTF-8">
	<title>Аукцион</title>
	<style>
		* { box-sizing: border-box; }
		body {
			font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
			background-color: #f3f4f6;
			color: #1f2937;
			max-width: 720px;
			margin: 30px auto;
			padding: 0 15px;
		}
		h1 { text-align: center; margin-bottom: 25px; color: #111827; }
		.card {
			background: #ffffff;
			border-radius: 10px;
			padding: 20px;
			margin-bottom: 18px;
			box-shadow: 0 2px 6px rgba(0, 0, 0, 0.06);
		}
		.card h3 { margin-top: 0; margin-bottom: 12px; font-size: 18px; }
		.form-row { display: flex; gap: 10px; flex-wrap: wrap; }
		input {
			padding: 9px 12px;
			border: 1px solid #d1d5db;
			border-radius: 6px;
			font-size: 14px;
			flex: 1;
			min-width: 130px;
		}
		input:focus { outline: none; border-color: #2563eb; }
		button {
			padding: 9px 18px;
			background-color: #2563eb;
			color: white;
			border: none;
			border-radius: 6px;
			font-size: 14px;
			font-weight: 500;
			cursor: pointer;
		}
		button:hover { background-color: #1d4ed8; }
		.header-bar {
			display: flex;
			justify-content: space-between;
			align-items: center;
			margin: 25px 0 15px;
		}
		.refresh-btn {
			text-decoration: none;
			color: #2563eb;
			font-size: 14px;
			font-weight: 500;
		}
		.lot-grid { display: flex; gap: 18px; align-items: flex-start; }
		.lot-img {
			width: 140px;
			height: 140px;
			object-fit: cover;
			border-radius: 8px;
			border: 1px solid #e5e7eb;
			flex-shrink: 0;
		}
		.lot-info { flex: 1; }
		.lot-title { font-size: 18px; font-weight: 600; margin: 0 0 8px; }
		.price { font-size: 20px; font-weight: 700; color: #059669; margin: 6px 0; }
		.meta { font-size: 14px; color: #4b5563; margin-bottom: 10px; }
		.badge {
			display: inline-block;
			padding: 3px 9px;
			border-radius: 12px;
			font-size: 12px;
			font-weight: 600;
		}
		.badge-active { background: #dcfce7; color: #166534; }
		.badge-closed { background: #fee2e2; color: #991b1b; }
	</style>
</head>
<body>
	<h1>Онлайн-аукцион</h1>

	<div class="card">
		<h3>Выставить новый лот</h3>
		<form action="/create" method="POST" class="form-row">
			<input type="text" name="title" placeholder="Название (одно слово)" required>
			<input type="text" name="image" placeholder="URL картинки (необязательно)">
			<input type="number" name="price" placeholder="Цена (руб.)" required>
			<input type="number" name="sec" placeholder="Сек." value="60" style="max-width: 85px;" required>
			<button type="submit">Создать</button>
		</form>
	</div>

	<div class="header-bar">
		<h3 style="margin: 0;">Актуальные лоты</h3>
		<a href="/" class="refresh-btn">↻ Обновить список</a>
	</div>

	{{range .}}
		<div class="card">
			<div class="lot-grid">
				{{if .Image}}
					<img src="{{.Image}}" alt="Фото" class="lot-img">
				{{end}}
				<div class="lot-info">
					<div style="display: flex; justify-content: space-between; align-items: center;">
						<h4 class="lot-title">#{{.ID}} {{.Title}}</h4>
						{{if .IsClosed}}
							<span class="badge badge-closed">Торги окончены</span>
						{{else}}
							<span class="badge badge-active">Идут торги</span>
						{{end}}
					</div>

					<div class="price">{{.Price}} ₽</div>
					<div class="meta">
						{{if .IsClosed}}
							Победитель: <b>{{.Winner}}</b>
						{{else}}
							Текущий лидер: <b>{{.Winner}}</b>
						{{end}}
					</div>

					{{if not .IsClosed}}
					<form action="/bid" method="POST" class="form-row">
						<input type="hidden" name="id" value="{{.ID}}">
						<input type="text" name="bidder" placeholder="Ваше имя" required>
						<input type="number" name="amount" placeholder="Новая ставка" required>
						<button type="submit">Поставить</button>
					</form>
					{{end}}
				</div>
			</div>
		</div>
	{{else}}
		<div class="card" style="text-align: center; color: #6b7280;">
			Лотов пока нет. Добавьте первый товар выше!
		</div>
	{{end}}
</body>
</html>`

var tmpl = template.Must(template.New("index").Parse(page))

func showHome(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	tmpl.Execute(w, lots)
	mu.Unlock()
}

func createLot(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	image := r.FormValue("image")
	price, _ := strconv.Atoi(r.FormValue("price"))
	sec, _ := strconv.Atoi(r.FormValue("sec"))

	endTime := time.Now().Add(time.Duration(sec) * time.Second)

	mu.Lock()
	lots[nextID] = &Lot{
		ID:       nextID,
		Title:    title,
		Image:    image,
		Price:    price,
		Winner:   "нет",
		EndsAt:   endTime,
		IsClosed: false,
	}
	nextID++
	saveToFile()
	mu.Unlock()

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func makeBid(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	amount, _ := strconv.Atoi(r.FormValue("amount"))
	bidder := r.FormValue("bidder")

	mu.Lock()

	lot, exists := lots[id]
	if !exists || lot.IsClosed || time.Now().After(lot.EndsAt) {
		mu.Unlock()
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	if amount > lot.Price {
		lot.Price = amount
		lot.Winner = bidder
		saveToFile()
	}

	mu.Unlock()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func checkLotsTimer() {
	for {
		time.Sleep(1 * time.Second)

		mu.Lock()
		changed := false
		for _, lot := range lots {
			if !lot.IsClosed && time.Now().After(lot.EndsAt) {
				lot.IsClosed = true
				changed = true
				fmt.Println("Лот закрыт:", lot.Title, "Победитель:", lot.Winner)
			}
		}
		if changed {
			saveToFile()
		}
		mu.Unlock()
	}
}

func main() {
	loadFromFile()

	go checkLotsTimer()

	http.HandleFunc("/", showHome)
	http.HandleFunc("/create", createLot)
	http.HandleFunc("/bid", makeBid)

	fmt.Println("Сервер запущен: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
