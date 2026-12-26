# Modo de inicialização com flag --ui

O binário aceita a flag `--ui` para ativar a camada de interface (Go Templ + HTMX). Sem a flag, sobe apenas a API Fiber. Essa separação permite usar o serviço em ambientes headless (CI, containers mínimos) sem carregar dependências de template e assets estáticos. A alternativa de subcomandos (`serve`, `serve --with-ui`) foi considerada, mas descartada por adicionar complexidade antes de haver outros subcomandos que justifiquem o padrão.
