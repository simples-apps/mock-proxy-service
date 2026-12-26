# Mock Padrão como pré-requisito para o Circuit Breaker abrir

O **Circuit Breaker** de uma **Integração** só abre o circuito se houver um **Mock Padrão** cadastrado para ela. Sem **Mock Padrão**, o serviço continua encaminhando para a **Integração** real mesmo após atingir o limiar de falhas.

A motivação é evitar que o circuito abra e retorne silêncio ou erro 503 genérico numa integração sem fallback definido — o que seria pior do que continuar tentando a integração real e deixar o erro chegar ao consumidor com contexto. O desenvolvedor que cadastra uma **Integração** declara explicitamente qual é o comportamento degradado aceitável ao definir o **Mock Padrão**; sem essa declaração, o serviço assume que não há comportamento degradado aceitável.

**Regras Mock** com match específico continuam funcionando independentemente do **Mock Padrão** — elas são acionadas pelo **Modo** da integração, não pelo estado do **Circuit Breaker**.
