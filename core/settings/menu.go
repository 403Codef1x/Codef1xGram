// Package settings описывает экран настроек Codef1xGram.
//
// Меню декларативное: клиент рендерит его нативными средствами (Qt на
// десктопе), поэтому новая опция добавляется один раз здесь и появляется
// во всех сборках.
package settings

// Widget — тип строки настроек.
type Widget string

const (
	WidgetToggle Widget = "toggle"
	WidgetChoice Widget = "choice"
	WidgetAction Widget = "action"
	WidgetText   Widget = "text"
	WidgetInfo   Widget = "info"
)

// Option — вариант для WidgetChoice.
type Option struct {
	Value    string `json:"value"`
	TitleKey string `json:"title_key"`
}

// Row — одна строка настроек.
type Row struct {
	Key            string   `json:"key"`
	TitleKey       string   `json:"title_key"`
	DescriptionKey string   `json:"description_key,omitempty"`
	Widget         Widget   `json:"widget"`
	Value          string   `json:"value,omitempty"`
	Options        []Option `json:"options,omitempty"`
	Command        string   `json:"command,omitempty"`
}

// Section — группа строк.
type Section struct {
	Key      string `json:"key"`
	TitleKey string `json:"title_key"`
	Rows     []Row  `json:"rows"`
}

// Menu возвращает описание экрана «Настройки Codef1xGram».
func Menu() []Section {
	return []Section{
		{
			Key:      "appearance",
			TitleKey: "codef1x_settings_section_appearance",
			Rows: []Row{
				{
					Key:      "appearance.theme",
					TitleKey: "codef1x_settings_theme",
					Widget:   WidgetChoice,
					Value:    "system",
					Options: []Option{
						{Value: "system", TitleKey: "codef1x_settings_theme_system"},
						{Value: "dark", TitleKey: "codef1x_settings_theme_dark"},
						{Value: "light", TitleKey: "codef1x_settings_theme_light"},
					},
				},
				{
					Key:      "appearance.accent",
					TitleKey: "codef1x_settings_accent",
					Widget:   WidgetChoice,
					Value:    "blue",
					Options: []Option{
						{Value: "blue", TitleKey: "codef1x_settings_accent_blue"},
						{Value: "violet", TitleKey: "codef1x_settings_accent_violet"},
						{Value: "green", TitleKey: "codef1x_settings_accent_green"},
						{Value: "orange", TitleKey: "codef1x_settings_accent_orange"},
					},
				},
				{
					Key:      "appearance.radius",
					TitleKey: "codef1x_settings_radius",
					Widget:   WidgetChoice,
					Value:    "medium",
					Options: []Option{
						{Value: "small", TitleKey: "codef1x_settings_radius_small"},
						{Value: "medium", TitleKey: "codef1x_settings_radius_medium"},
						{Value: "large", TitleKey: "codef1x_settings_radius_large"},
					},
				},
				{
					Key:      "appearance.compact",
					TitleKey: "codef1x_settings_compact",
					Widget:   WidgetToggle,
					Value:    "0",
				},
				{
					Key:      "appearance.glass",
					TitleKey: "codef1x_settings_glass",
					Widget:   WidgetToggle,
					Value:    "1",
				},
			},
		},
		{
			Key:      "connection",
			TitleKey: "codef1x_settings_section_connection",
			Rows: []Row{
				{
					Key:      "connection.enabled",
					TitleKey: "codef1x_settings_connection_enabled",
					Widget:   WidgetToggle,
					Value:    "0",
					Command:  "connection.toggle",
				},
				{
					Key:      "connection.servers",
					TitleKey: "codef1x_settings_servers",
					Widget:   WidgetAction,
					Command:  "servers.open",
				},
				{
					Key:      "connection.subscription",
					TitleKey: "codef1x_settings_subscription",
					Widget:   WidgetAction,
					Command:  "subscription.add",
				},
			},
		},
		{
			Key:      "about",
			TitleKey: "codef1x_settings_section_about",
			Rows: []Row{
				{Key: "about.version", TitleKey: "codef1x_settings_version", Widget: WidgetInfo},
				{Key: "about.source", TitleKey: "codef1x_settings_source", Widget: WidgetAction, Command: "about.source"},
			},
		},
	}
}
