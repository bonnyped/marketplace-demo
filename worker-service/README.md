# Воркер доставки

Получает из Kafka события `order.created`, рассчитывает стоимость доставки в валюте заказа и публикует результат в `order.delivery.calculated`. Курсы валют запрашивает по HTTP и кэширует в Redis. В демо источник курсов возвращает фиксированное тестовое значение.

- [Обработчик события](internal/app/handler/event/order/order.go)
- [Расчёт доставки](internal/app/service/delivery/delivery.go)
- [Кэш курсов](internal/app/service/currency/currency.go) и [его тесты](internal/app/service/currency/currency_test.go)

Для запуска всех сервисов используйте [инструкцию в корне](../README.md#запуск).
