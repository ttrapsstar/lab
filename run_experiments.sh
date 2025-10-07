if [ ! -f "data/online_retail.csv" ] && [ ! -f "data/test_retail.csv" ]; then
    echo "Датасет не найден. Будет использован тестовый датасет test_retail.csv"
    echo "Для полного тестирования загрузите Online Retail с UCI Machine Learning Repository"
    echo "URL: https://archive.ics.uci.edu/ml/datasets/Online+Retail"
    

    if [ -f "data/test_retail.csv" ]; then
        DATASET="data/test_retail.csv"
    else
        echo "Тестовый датасет также не найден. Пожалуйста, создайте директорию data и поместите туда датасет"
        mkdir -p data
        exit 1
    fi
else

    if [ -f "data/online_retail.csv" ]; then
        DATASET="data/online_retail.csv"
    else

        DATASET="data/test_retail.csv"
    fi
fi


MIN_SUPPORTS="0.1,0.2,0.3"
MIN_CONFIDENCES="0.5,0.7,0.9"
OUTPUT_DIR="results"
TOP_RULES=10
MAX_LENGTH=3


while [[ $# -gt 0 ]]; do
    key="$1"
    case $key in
        --supports)
            MIN_SUPPORTS="$2"
            shift 2
            ;;
        --confidences)
            MIN_CONFIDENCES="$2"
            shift 2
            ;;
        --output)
            OUTPUT_DIR="$2"
            shift 2
            ;;
        --top)
            TOP_RULES="$2"
            shift 2
            ;;
        --max-length)
            MAX_LENGTH="$2"
            shift 2
            ;;
        *)
            echo "Неизвестный параметр: $1"
            echo "Использование: $0 [--supports значения] [--confidences значения] [--output директория] [--top количество] [--max-length число]"
            exit 1
            ;;
    esac
done

echo "Запуск экспериментов с параметрами:"
echo "Датасет: $DATASET"
echo "Минимальная поддержка: $MIN_SUPPORTS"
echo "Минимальная достоверность: $MIN_CONFIDENCES"
echo "Директория результатов: $OUTPUT_DIR"
echo "Количество топ-правил: $TOP_RULES"
echo "Максимальная длина наборов: $MAX_LENGTH"
echo ""


./association-rules -dataset "$DATASET" -min-supports "$MIN_SUPPORTS" -min-confidences "$MIN_CONFIDENCES" -output "$OUTPUT_DIR" -top-rules "$TOP_RULES" -max-length "$MAX_LENGTH"


if [ $? -eq 0 ]; then
    echo "Эксперименты успешно завершены. Результаты доступны в директории $OUTPUT_DIR"
else
    echo "Произошла ошибка при выполнении экспериментов."
    exit 1
fi 