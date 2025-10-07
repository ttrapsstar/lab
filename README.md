# Исследование алгоритмов ассоциативных правил

Данный проект реализует и сравнивает алгоритмы построения ассоциативных правил:
- Apriori
- FP-Growth
- Eclat

Проект позволяет провести анализ производительности алгоритмов и качества генерируемых правил на датасете Online Retail из UCI Machine Learning Repository.

## Установка и настройка

### Требования
- Go 1.16 или выше
- Датасет Online Retail в формате CSV (можно скачать с [UCI Machine Learning Repository](https://archive.ics.uci.edu/ml/datasets/Online+Retail))


## Использование

### Запуск с настройками по умолчанию

```bash
./association-rules -dataset data/test_retail.csv
```

### Доступные параметры

- `-dataset`: Путь к CSV-файлу датасета (обязательный параметр)
- `-min-supports`: Список значений минимальной поддержки через запятую (по умолчанию "0.01,0.05,0.1")
- `-min-confidences`: Список значений минимальной достоверности через запятую (по умолчанию "0.5,0.7,0.9")
- `-output`: Директория для сохранения результатов (по умолчанию "results")
- `-top-rules`: Количество лучших правил для вывода (по умолчанию 10)

### Пример запуска с пользовательскими параметрами

```bash
./association-rules -dataset data/online_retail.csv -min-supports 0.005,0.01,0.02 -min-confidences 0.6,0.8 -output results_custom -top-rules 20
```

## Результаты

Программа создает следующие файлы в указанной директории результатов:

1. `benchmark_results.txt` - содержит информацию о времени выполнения и потреблении памяти для каждого алгоритма при разных параметрах
2. `rules_<algorithm>_<min_support>_<min_confidence>.txt` - содержит топ-N правил, сгенерированных каждым алгоритмом для каждой комбинации параметров

## Структура проекта

```
association-rules/
├── cmd/
│   └── main.go              # Главный файл программы
├── pkg/
│   ├── algorithms/          # Реализации алгоритмов
│   │   ├── algorithm.go     # Интерфейс алгоритмов
│   │   ├── apriori.go       # Реализация Apriori
│   │   ├── fp_growth.go     # Реализация FP-Growth
│   │   └── eclat.go         # Реализация Eclat
│   ├── benchmark/           # Утилиты для бенчмаркинга
│   │   └── benchmark.go
│   ├── models/              # Модели данных
│   │   └── transaction.go
│   └── utils/               # Вспомогательные функции
│       └── dataset.go       # Загрузка и обработка датасета
├── results/                 # Директория для результатов (создается автоматически)
├── go.mod
└── README.md
```


## Дополнительные ресурсы

- [Описание алгоритма Apriori](https://en.wikipedia.org/wiki/Apriori_algorithm)
- [Описание алгоритма FP-Growth](https://en.wikipedia.org/wiki/Association_rule_learning#FP-growth_algorithm)
- [Описание алгоритма Eclat](https://en.wikipedia.org/wiki/Association_rule_learning#Eclat_algorithm) 