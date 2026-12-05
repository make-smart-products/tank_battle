package main

import (
	"bytes"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/make-smart-products/tank_battle/internal/game"
	"golang.org/x/image/font/gofont/goregular"
	"strings"
)

var uiFont *text.GoTextFaceSource
var ru = map[string]string{
	"KEYBOARD SETTINGS": "НАСТРОЙКА КЛАВИШ", "ARROWS TO SELECT": "СТРЕЛКИ: ВЫБОР", "ENTER CHANGE | BACKSPACE RESET": "ENTER: ИЗМЕНИТЬ | BACKSPACE: СБРОС",
	"ESC: BACK": "ESC: НАЗАД", "NO CHANGE": "БЕЗ ИЗМЕНЕНИЙ", "DEFAULTS RESTORED": "НАСТРОЙКИ СБРОШЕНЫ", "CHANGED FOR THIS SESSION": "ДЕЙСТВУЕТ ДО ВЫХОДА",
	"PRESS ONE KEY (ESC CANCELS)": "НАЖМИТЕ ОДНУ КЛАВИШУ (ESC: ОТМЕНА)", "ALREADY ASSIGNED / NO CHANGE": "УЖЕ НАЗНАЧЕНА / БЕЗ ИЗМЕНЕНИЙ",
	"RESERVED OR UNSUPPORTED / NO CHANGE": "КЛАВИША НЕДОСТУПНА", "DEFAULTS: SETTINGS UNAVAILABLE": "НАСТРОЙКИ НЕДОСТУПНЫ",
	"PAUSED | ESC OR R": "ПАУЗА | ESC ИЛИ R", "CAMPAIGN COMPLETE | M": "КАМПАНИЯ ПРОЙДЕНА | M", "FINAL CLEAR | ENTER": "ФИНАЛ ПРОЙДЕН | ENTER",
	"CLEAR | ENTER: NEXT": "ПОБЕДА | ENTER: ДАЛЬШЕ", "GAME OVER | R: RETRY | M: MENU": "КОНЕЦ | R: ПОВТОР | M: МЕНЮ",
	"35 ORIGINAL MAPS": "35 ОРИГИНАЛЬНЫХ КАРТ", "ENTER: SOLO   2: CO-OP": "ENTER: ОДИН   2: ВДВОЁМ",
	"C: CONTINUE SOLO  V: CO-OP": "C: ПРОДОЛЖИТЬ ОДИН   V: ВДВОЁМ", "F1: KEYS   F4: RECORDS   L: RU": "F1: КЛАВИШИ  F4: РЕКОРДЫ  L: EN",
	"F11: FULLSCREEN | ESC: PAUSE": "F11: ПОЛНЫЙ ЭКРАН | ESC: ПАУЗА", "SOLO RECORDS": "РЕКОРДЫ: ОДИН ИГРОК", "CO-OP RECORDS": "РЕКОРДЫ: ДВА ИГРОКА",
	"2: MODE   ESC: BACK": "2: РЕЖИМ    ESC: НАЗАД", "NO RECORDS": "НЕТ РЕКОРДОВ", "SAVE UNAVAILABLE": "СОХРАНЕНИЕ НЕДОСТУПНО", "NO SAVED CAMPAIGN": "НЕТ СОХРАНЕНИЯ",
	"LIFE": "ЖИЗНЬ", "SHIELD": "ЩИТ", "POWER": "МОЩНОСТЬ", "SPEED": "СКОРОСТЬ", "FREEZE": "СТОП", "BLAST": "ВЗРЫВ", "FORTIFY": "БАЗА+",
	"P: LEVEL SELECT": "P: ВЫБОР УРОВНЯ", "PRACTICE LEVEL": "ТРЕНИРОВКА: УРОВЕНЬ", "ARROWS: LEVEL | ENTER: START": "СТРЕЛКИ: УРОВЕНЬ | ENTER: СТАРТ", "PRACTICE CLEAR | R OR M": "ТРЕНИРОВКА ПРОЙДЕНА | R ИЛИ M", "BASE OK": "БАЗА ЦЕЛА", "BASE LOST": "БАЗА УНИЧТОЖЕНА", "BONUS: ": "БОНУС: ", "UP": "ВВЕРХ", "RIGHT": "ВПРАВО", "DOWN": "ВНИЗ", "LEFT": "ВЛЕВО", "FIRE": "ОГОНЬ",
}

func initFont() error {
	f, e := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	uiFont = f
	return e
}
func (a *app) tr(s string) string {
	if a.profile.Language != "ru" {
		return s
	}
	if v, ok := ru[s]; ok {
		return v
	}
	if strings.HasPrefix(s, "SAVED: ") {
		return "СОХРАНЕНО: " + strings.TrimPrefix(s, "SAVED: ")
	}
	return s
}
func (a *app) label(s *ebiten.Image, t string, x, y int) {
	a.drawLabel(s, t, x, y, false)
}
func (a *app) drawLabel(s *ebiten.Image, t string, x, y int, centered bool) {
	t = a.tr(t)
	op := &text.DrawOptions{}
	face := &text.GoTextFace{Source: uiFont, Size: 9}
	wid, _ := text.Measure(t, face, 0)
	if centered {
		if wid > 196 {
			op.GeoM.Scale(196/wid, 1)
			wid = 196
		}
		x -= int(wid / 2)
	} else if wid > float64(236-x) {
		op.GeoM.Scale(float64(236-x)/wid, 1)
	}
	op.GeoM.Scale(artScale, artScale)
	op.GeoM.Translate(float64(x*artScale), float64(y*artScale))
	text.Draw(s, t, face, op)
}

func (a *app) updatePractice() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		a.selectLevel = false
		return
	}
	maxLevel := 0
	if s := a.profile.Saves[0]; s != nil {
		maxLevel = s.Level
	}
	for _, r := range a.profile.Records[0] {
		maxLevel = max(maxLevel, r.Level-1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) {
		a.practiceLevel = max(0, a.practiceLevel-1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) {
		a.practiceLevel = min(maxLevel, a.practiceLevel+1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		chosen := a.practiceLevel
		a.start(false)
		a.campaign, _ = game.ResumeCampaign(a.levels, false, game.Checkpoint{Level: chosen, Lives: 3})
		a.practice = true
		a.selectLevel = false
	}
}
func (a *app) drawPractice(s *ebiten.Image) {
	rect(s, 20, 45, 200, 130, rgb(19, 28, 37))
	a.label(s, "PRACTICE LEVEL", 35, 60)
	a.label(s, fmt.Sprintf("%02d / 35", a.practiceLevel+1), 35, 80)
	a.label(s, a.levelName(a.practiceLevel), 35, 95)
	a.label(s, "ARROWS: LEVEL | ENTER: START", 35, 118)
	a.label(s, "ESC: BACK", 35, 136)
}
func (a *app) mode() int {
	if a.campaign.Coop {
		return 1
	}
	return 0
}
func (a *app) saveProfile() {
	if game.SaveProgress(a.progressPath, a.profile, len(a.levels)) != nil {
		a.progressNotice = "SAVE UNAVAILABLE"
	} else {
		a.progressNotice = ""
	}
}
func (a *app) resume(mode int) {
	s := a.profile.Saves[mode]
	if s == nil {
		a.progressNotice = "NO SAVED CAMPAIGN"
		return
	}
	c, e := game.ResumeCampaign(a.levels, mode == 1, *s)
	if e != nil {
		a.progressNotice = "SAVE UNAVAILABLE"
		return
	}
	a.campaign = c
	a.practice = false
	a.menu = false
	a.effects = nil
	a.recorded = false
	a.progressNotice = ""
}
func (a *app) record(completed bool) {
	if a.recorded {
		return
	}
	a.recorded = true
	a.profile.AddRecord(a.mode(), game.Record{Level: a.campaign.Index + 1, Score: a.campaign.World.Score, Completed: completed})
	a.saveProfile()
}
func (a *app) updateRecords() {
	if inpututil.IsKeyJustPressed(ebiten.KeyDigit2) {
		a.recordsMode = 1 - a.recordsMode
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyF4) {
		a.records = false
	}
}
func (a *app) drawRecords(s *ebiten.Image) {
	rect(s, 20, 16, 200, 193, rgb(19, 28, 37))
	title := "SOLO RECORDS"
	if a.recordsMode == 1 {
		title = "CO-OP RECORDS"
	}
	a.label(s, title, 30, 25)
	rs := a.profile.Records[a.recordsMode]
	if len(rs) == 0 {
		a.label(s, "NO RECORDS", 30, 60)
	}
	for i, r := range rs {
		status := ""
		if r.Completed {
			status = " *"
		}
		a.label(s, fmt.Sprintf("%2d. %06d  [%02d/35]%s", i+1, r.Score, r.Level, status), 36, 46+i*13)
	}
	a.label(s, "2: MODE   ESC: BACK", 30, 188)
}
func (a *app) levelName(i int) string {
	names := [...]string{"Литейный переход", "Медное депо", "Ночной перекрёсток", "Сигнальный двор", "Стеклянная цитадель", "Тростниковый мост", "Поворот курьера", "Ворота карьера", "Северное кольцо", "Восьмая стрелка", "Туманный коридор", "Ступени шлюзов", "Три силоса", "Ледяная чаша", "Кедровый перевал", "Сланцевая галерея", "Дельта канала", "Кварталы фонарей", "Инеистая гавань", "Медная спираль", "Транспортные спицы", "Волноломы", "Соляной ромб", "Линия разлома", "Колёсный дом", "Гранитные высоты", "Приливные арки", "Сетка основателей", "Железная лагуна", "Восемь проспектов", "Туманные бастионы", "Хрустальный водослив", "Бумажный лабиринт", "Чёрное стекло", "Последний сигнал"}
	if a.profile.Language == "ru" && i >= 0 && i < len(names) {
		return names[i]
	}
	return a.levels[i].Name
}
