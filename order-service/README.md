# Сервис заказов

При создании заказа получает сведения о товарах из каталога по gRPC, сохраняет заказ в PostgreSQL и публикует событие `order.created` в Kafka. Отдельный обработчик принимает `order.delivery.calculated` и записывает рассчитанную стоимость доставки.

- [Создание заказа и отправка события](internal/app/service/order/order.go)
- [Обработка результата расчёта](internal/app/handler/event/order/order.go)
- [Миграции PostgreSQL](migration/postgres)

Для запуска всех сервисов используйте [инструкцию в корне](../README.md#запуск).
