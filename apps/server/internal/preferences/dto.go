package preferences

// Input is the full replacement payload accepted by PUT /users/me/preferences.
type Input struct {
	Theme           string            `json:"theme"`
	DefaultLanguage string            `json:"defaultLanguage"`
	CodeTemplates   map[string]string `json:"codeTemplates"`
}

// View is the API representation of a user's preferences.
type View struct {
	Theme           string            `json:"theme"`
	DefaultLanguage string            `json:"defaultLanguage"`
	CodeTemplates   map[string]string `json:"codeTemplates"`
}

func defaultView() View {
	return View{
		Theme:           ThemeDark,
		DefaultLanguage: DefaultLanguage,
		CodeTemplates:   map[string]string{},
	}
}

func viewFromModel(p *Preference) *View {
	templates := p.CodeTemplates.Data
	if templates == nil {
		templates = map[string]string{}
	}
	return &View{
		Theme:           p.Theme,
		DefaultLanguage: p.DefaultLanguage,
		CodeTemplates:   templates,
	}
}
