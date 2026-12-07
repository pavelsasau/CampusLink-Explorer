package main // Paquet principal | Главный пакет

import (
	"encoding/json" // JSON | Данные API
	"fmt"           // Formatage | Форматирование
	"log"           // Journal | Журнал ошибок
	"net/http"      // HTTP | Запросы
	"net/url"       // URL | Адреса страниц
	"regexp"        // Validation | Проверка
	"sort"          // Tri | Сортировка
	"strconv"       // Conversion | Преобразование
	"strings"       // Texte | Текст
	"time"          // Délais | Время ожидания
)

type GeoCity struct { // Ville | Город
	Name       string  `json:"name"`       // Nom | Название
	Latitude   float64 `json:"lat"`        // Latitude | Широта
	Longitude  float64 `json:"lon"`        // Longitude | Долгота
	Population int     `json:"population"` // Habitants | Население
}

type CitiesResponse struct { // Réponse API | Ответ API
	Settlements []GeoCity `json:"settlements"` // Villes | Города
}

type RegionPage struct { // Données HTML | Данные страницы
	Country       string    // Pays | Страна
	RegionID      int       // Région | ID региона
	Cities        []GeoCity // Villes visibles | Города на странице
	Total         int       // Résultats filtrés | Всего найдено
	Search        string    // Recherche | Поиск
	MinPopulation int       // Population minimale | Мин. население
	Page          int       // Page actuelle | Текущая страница
	TotalPages    int       // Nombre de pages | Количество страниц
	PerPage       int       // Villes par page | Городов на странице
	HasPrevious   bool      // Page précédente ? | Есть предыдущая?
	HasNext       bool      // Page suivante ? | Есть следующая?
	PreviousURL   string    // Lien précédent | Ссылка назад
	NextURL       string    // Lien suivant | Ссылка далее
}

func GetCities(countryCode string, regionID int) ([]GeoCity, error) { // Charger les villes | Загрузить города

	apiURL := fmt.Sprintf(
		"https://api.placedb.org/v1/cities/%s/%d.json",
		countryCode, regionID,
	)

	client := http.Client{Timeout: 15 * time.Second} // Limite 15 s | Лимит 15 сек.

	response, err := client.Get(apiURL) // Appeler l'API | Запросить API
	if err != nil {                     // Erreur réseau ? | Ошибка сети?
		return nil, err
	}
	defer response.Body.Close() // Fermer la réponse | Закрыть ответ

	if response.StatusCode != http.StatusOK { // Vérifier HTTP | Проверить HTTP
		return nil, fmt.Errorf("erreur API : %d", response.StatusCode)
	}

	var data CitiesResponse // Résultat JSON | Результат JSON

	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return nil, err // JSON invalide | Ошибка JSON
	}

	return data.Settlements, nil // Retourner les villes | Вернуть города
}

func regionPage(w http.ResponseWriter, r *http.Request) { // Page région | Страница региона

	country := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("country"))) // Code pays | Код страны

	validCode := regexp.MustCompile(`^[A-Z]{2}$`) // Deux lettres | Две буквы

	if !validCode.MatchString(country) { // Pays valide ? | Страна правильная?
		http.Error(w, "Code pays invalide", http.StatusBadRequest)
		return
	}

	regionID, err := strconv.Atoi(r.URL.Query().Get("id")) // ID région | ID региона

	if err != nil || regionID <= 0 { // Vérifier ID | Проверить ID
		http.Error(w, "ID de région invalide", http.StatusBadRequest)
		return
	}

	search := strings.TrimSpace(r.URL.Query().Get("search")) // Recherche | Поиск

	minPopulation := 0                             // Par défaut | По умолчанию
	popText := r.URL.Query().Get("min_population") // Filtre | Фильтр

	if popText != "" { // Filtre présent ? | Фильтр указан?
		minPopulation, err = strconv.Atoi(popText) // Texte en nombre | Текст в число

		if err != nil || minPopulation < 0 { // Valeur correcte ? | Число правильное?
			http.Error(w, "Population invalide", http.StatusBadRequest)
			return
		}
	}

	perPage := 10                              // Dix villes par défaut | По умолчанию 10 городов
	limitText := r.URL.Query().Get("per_page") // Choix du nombre | Выбор количества

	if limitText != "" {
		perPage, err = strconv.Atoi(limitText) // Convertir | Преобразовать
		if err != nil || (perPage != 10 && perPage != 20 && perPage != 30) {
			http.Error(w, "Nombre par page invalide", http.StatusBadRequest)
			return
		}
	}

	page := 1                             // Première page | Первая страница
	pageText := r.URL.Query().Get("page") // Numéro demandé | Номер страницы

	if pageText != "" {
		page, err = strconv.Atoi(pageText) // Convertir | Преобразовать
		if err != nil || page < 1 {
			http.Error(w, "Page invalide", http.StatusBadRequest)
			return
		}
	}

	cities, err := GetCities(country, regionID) // Charger les villes | Загрузить города

	if err != nil { // Erreur API ? | Ошибка API?
		log.Println(err)
		http.Error(w, "Service indisponible", http.StatusBadGateway)
		return
	}

	filtered := make([]GeoCity, 0) // Liste filtrée | Отобранные города

	for _, city := range cities { // Parcourir les villes | Перебрать города

		nameOK := strings.Contains(
			strings.ToLower(city.Name),
			strings.ToLower(search),
		) // Nom correspondant ? | Название подходит?

		populationOK := city.Population >= minPopulation // Population OK ? | Население подходит?

		if nameOK && populationOK { // Deux filtres OK | Оба фильтра подходят
			filtered = append(filtered, city) // Ajouter | Добавить
		}
	}

	sort.Slice(filtered, func(i, j int) bool { // Trier par population | Сортировать по населению
		return filtered[i].Population > filtered[j].Population // Décroissant | По убыванию
	})

	total := len(filtered) // Total filtré | Всего после фильтров

	totalPages := (total + perPage - 1) / perPage // Calcul des pages | Расчёт страниц
	if totalPages == 0 {
		totalPages = 1 // Une page vide | Одна пустая страница
	}

	if page > totalPages { // Limiter la page | Ограничить номер страницы
		page = totalPages
	}

	start := (page - 1) * perPage // Début | Начало списка
	end := start + perPage        // Fin | Конец списка

	if end > total { // Ne pas dépasser | Не выходить за пределы
		end = total
	}

	visibleCities := filtered[start:end] // Découper la liste | Взять нужную часть

	makePageURL := func(number int) string { // Créer un lien | Создать ссылку
		params := url.Values{} // Paramètres URL | Параметры адреса
		params.Set("country", country)
		params.Set("id", strconv.Itoa(regionID))
		params.Set("search", search)
		params.Set("min_population", strconv.Itoa(minPopulation))
		params.Set("per_page", strconv.Itoa(perPage))
		params.Set("page", strconv.Itoa(number))
		return "/region?" + params.Encode() // Lien complet | Полная ссылка
	}

	data := RegionPage{ // Préparer HTML | Подготовить HTML
		Country:       country,
		RegionID:      regionID,
		Cities:        visibleCities,
		Total:         total,
		Search:        search,
		MinPopulation: minPopulation,
		Page:          page,
		TotalPages:    totalPages,
		PerPage:       perPage,
		HasPrevious:   page > 1,
		HasNext:       page < totalPages,
		PreviousURL:   makePageURL(page - 1),
		NextURL:       makePageURL(page + 1),
	}

	renderPage(w, "region.html", data) // Afficher HTML | Показать страницу
}
