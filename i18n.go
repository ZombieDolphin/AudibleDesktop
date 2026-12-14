// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
package main

// Language identifiers are stable preference values, not translated display names.
var languages = []struct{ code, name string }{
	{"en", "English"}, {"fr", "Français"}, {"es", "Español"},
	{"ko", "한국어"}, {"ja", "日本語"}, {"zh", "简体中文"},
}

var language = "en"

func validLanguage(code string) bool {
	for _, l := range languages {
		if l.code == code {
			return true
		}
	}
	return false
}

// English keys are the default text and the fallback for unknown languages.
// Translation columns: French, Spanish, Korean, Japanese, Simplified Chinese.
var translations = map[string][5]string{
	"Open player for controls":              {"Ouvrir pour les commandes", "Abrir para controlar", "플레이어에서 조작", "プレーヤーで操作", "打开播放器进行控制"},
	"About":                                 {"À propos", "Acerca de", "정보", "情報", "关于"},
	"Created by":                            {"Créé par", "Creado por", "제작:", "制作者:", "创建者:"},
	"Show license notices?":                 {"Afficher les licences ?", "¿Mostrar las licencias?", "라이선스를 표시할까요?", "ライセンスを表示しますか？", "显示许可证声明？"},
	"Home":                                  {"Accueil", "Inicio", "홈", "ホーム", "首页"},
	"Library":                               {"Bibliothèque", "Biblioteca", "라이브러리", "ライブラリ", "书库"},
	"Options":                               {"Options", "Opciones", "설정", "設定", "设置"},
	"Player":                                {"Lecteur", "Reproductor", "플레이어", "プレーヤー", "播放器"},
	"Back to Audible":                       {"Retour à Audible", "Volver a Audible", "Audible로 돌아가기", "Audibleに戻る", "返回 Audible"},
	"Open player":                           {"Ouvrir le lecteur", "Abrir reproductor", "플레이어 열기", "プレーヤーを開く", "打开播放器"},
	"Last tab":                              {"Dernier onglet", "Última pestaña", "마지막 탭", "最後のタブ", "上次标签页"},
	"Dark theme":                            {"Thème sombre", "Tema oscuro", "어두운 테마", "ダークテーマ", "深色主题"},
	"Light theme":                           {"Thème clair", "Tema claro", "밝은 테마", "ライトテーマ", "浅色主题"},
	"Muted":                                 {"Son coupé", "Silenciado", "음소거됨", "消音中", "已静音"},
	"Mute":                                  {"Muet", "Silenciar", "음소거", "ミュート", "静音"},
	"NAVIGATION":                            {"NAVIGATION", "NAVEGACIÓN", "탐색", "ナビゲーション", "导航"},
	"PREFERENCES":                           {"PRÉFÉRENCES", "PREFERENCIAS", "환경설정", "設定", "偏好设置"},
	"Integrated player":                     {"Lecteur intégré", "Reproductor integrado", "내장 플레이어", "内蔵プレーヤー", "内置播放器"},
	"Minimized":                             {"Réduit", "Minimizado", "최소화됨", "最小化", "已最小化"},
	"Open":                                  {"Ouvert", "Abierto", "열림", "表示中", "已打开"},
	"Unofficial app":                        {"Application non officielle", "Aplicación no oficial", "비공식 앱", "非公式アプリ", "非官方应用"},
	"Unofficial":                            {"Non officielle", "No oficial", "비공식", "非公式", "非官方"},
	"Customize your experience":             {"Personnalisez votre expérience", "Personaliza tu experiencia", "사용 환경 설정", "使い方をカスタマイズ", "自定义使用体验"},
	"Your audiobook":                        {"Votre livre audio", "Tu audiolibro", "내 오디오북", "オーディオブック", "你的有声读物"},
	"Your preferences":                      {"Vos préférences", "Tus preferencias", "환경설정", "環境設定", "你的偏好设置"},
	"Settings are saved automatically.":     {"Réglages enregistrés automatiquement.", "Los ajustes se guardan automáticamente.", "설정이 자동으로 저장됩니다.", "設定は自動保存されます。", "设置将自动保存。"},
	"Application volume":                    {"Volume de l’application", "Volumen de la aplicación", "앱 볼륨", "アプリの音量", "应用音量"},
	"Independent of Windows master volume.": {"Indépendant du volume Windows.", "Independiente del volumen de Windows.", "Windows 전체 볼륨과 별개입니다.", "Windowsの全体音量とは独立しています。", "独立于 Windows 系统音量。"},
	"On startup":                            {"Au démarrage", "Al iniciar", "시작 시", "起動時", "启动时"},
	"Website appearance":                    {"Apparence du site", "Aspecto del sitio", "웹사이트 모양", "サイトの外観", "网站外观"},
	"App shell stays dark":                  {"Interface toujours sombre", "Interfaz siempre oscura", "앱은 항상 어두운 테마", "アプリは常にダーク", "应用界面始终为深色"},
	"Interface language":                    {"Langue de l’interface", "Idioma de la interfaz", "인터페이스 언어", "表示言語", "界面语言"},
	"Website language depends on Audible.":  {"La langue du site dépend d’Audible.", "El idioma del sitio depende de Audible.", "웹사이트 언어는 Audible에 따라 다릅니다.", "サイトの言語はAudibleに依存します。", "网站语言取决于 Audible。"},
	"Player minimized":                      {"Lecteur réduit", "Reproductor minimizado", "플레이어 최소화됨", "プレーヤーを最小化", "播放器已最小化"},
	"Audible player":                        {"Lecteur Audible", "Reproductor de Audible", "Audible 플레이어", "Audibleプレーヤー", "Audible 播放器"},
	"Starting WebView2…":                    {"Initialisation de WebView2…", "Iniciando WebView2…", "WebView2 시작 중…", "WebView2を起動中…", "正在启动 WebView2…"},
	"Waiting for playback":                  {"En attente de lecture", "Esperando reproducción", "재생 대기 중", "再生待機中", "等待播放"},
	"Windows mixer unavailable":             {"Mixeur Windows indisponible", "Mezclador de Windows no disponible", "Windows 믹서를 사용할 수 없음", "Windowsミキサー利用不可", "Windows 混音器不可用"},
	"Audible volume active":                 {"Volume Audible actif", "Volumen de Audible activo", "Audible 볼륨 활성화", "Audibleの音量調整中", "Audible 音量已启用"},
	"External link blocked":                 {"Lien externe bloqué", "Enlace externo bloqueado", "외부 링크 차단됨", "外部リンクをブロックしました", "外部链接已阻止"},
	"Loading interrupted — try again with ↻":      {"Chargement interrompu — réessayez avec ↻", "Carga interrumpida; inténtalo de nuevo con ↻", "로드 중단 — ↻로 다시 시도", "読み込み中断 — ↻で再試行", "加载中断 — 请用 ↻ 重试"},
	"Could not open player":                       {"Ouverture du lecteur impossible", "No se pudo abrir el reproductor", "플레이어를 열 수 없음", "プレーヤーを開けません", "无法打开播放器"},
	"Could not create player":                     {"Création du lecteur impossible", "No se pudo crear el reproductor", "플레이어를 만들 수 없음", "プレーヤーを作成できません", "无法创建播放器"},
	"WebView2 did not start":                      {"WebView2 n’a pas démarré", "WebView2 no se inició", "WebView2 시작 실패", "WebView2を起動できません", "WebView2 未启动"},
	"Could not create WebView2 window":            {"Impossible de créer la fenêtre WebView2", "No se pudo crear la ventana WebView2", "WebView2 창을 만들 수 없음", "WebView2ウィンドウを作成できません", "无法创建 WebView2 窗口"},
	"Microsoft Edge WebView2 Runtime unavailable": {"Microsoft Edge WebView2 Runtime indisponible", "Microsoft Edge WebView2 Runtime no disponible", "Microsoft Edge WebView2 Runtime을 사용할 수 없음", "Microsoft Edge WebView2 Runtime利用不可", "Microsoft Edge WebView2 Runtime 不可用"},
	"Install or repair the official Microsoft Edge WebView2 Runtime and restart Audible Desktop.": {"Installez ou réparez le runtime officiel Microsoft Edge WebView2, puis relancez Audible Desktop.", "Instala o repara Microsoft Edge WebView2 Runtime oficial y reinicia Audible Desktop.", "공식 Microsoft Edge WebView2 Runtime을 설치하거나 복구한 후 Audible Desktop을 다시 시작하세요.", "公式のMicrosoft Edge WebView2 Runtimeをインストールまたは修復し、Audible Desktopを再起動してください。", "请安装或修复官方 Microsoft Edge WebView2 Runtime，然后重新启动 Audible Desktop。"},
	"LOCALAPPDATA must be an absolute Windows path.":                                              {"LOCALAPPDATA doit être un chemin Windows absolu.", "LOCALAPPDATA debe ser una ruta absoluta de Windows.", "LOCALAPPDATA는 Windows 절대 경로여야 합니다.", "LOCALAPPDATAはWindowsの絶対パスである必要があります。", "LOCALAPPDATA 必须是 Windows 绝对路径。"},
	"AUDIBLE_DESKTOP_HOME must be an absolute Windows path.":                                      {"AUDIBLE_DESKTOP_HOME doit être un chemin Windows absolu.", "AUDIBLE_DESKTOP_HOME debe ser una ruta absoluta de Windows.", "AUDIBLE_DESKTOP_HOME은 Windows 절대 경로여야 합니다.", "AUDIBLE_DESKTOP_HOMEはWindowsの絶対パスである必要があります。", "AUDIBLE_DESKTOP_HOME 必须是 Windows 绝对路径。"},
	"Could not open data directory: ":                                                             {"Impossible d’ouvrir le dossier de données : ", "No se pudo abrir la carpeta de datos: ", "데이터 폴더를 열 수 없음: ", "データフォルダーを開けません: ", "无法打开数据目录："},
	"Audible Desktop is already open.":                                                            {"Audible Desktop est déjà ouvert.", "Audible Desktop ya está abierto.", "Audible Desktop이 이미 열려 있습니다.", "Audible Desktopはすでに起動しています。", "Audible Desktop 已打开。"},
	"Could not create Windows window.":                                                            {"Impossible de créer la fenêtre Windows.", "No se pudo crear la ventana de Windows.", "Windows 창을 만들 수 없음", "Windowsウィンドウを作成できません。", "无法创建 Windows 窗口。"},
}

func translate(code, key string) string {
	if row, ok := translations[key]; ok {
		for i, l := range languages[1:] {
			if l.code == code && row[i] != "" {
				return row[i]
			}
		}
	}
	return key
}
func tr(key string) string { return translate(language, key) }

// Audible Canada offers its own storefront languages independently of the native shell.
func storefront(code string) (string, string) {
	locale := "en_CA"
	if code == "fr" {
		locale = "fr_CA"
	}
	base := "https://www.audible.ca/" + locale + "/"
	return base, base + "library/titles"
}
