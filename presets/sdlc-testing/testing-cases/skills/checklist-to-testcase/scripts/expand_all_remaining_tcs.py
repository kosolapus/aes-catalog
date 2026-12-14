#!/usr/bin/env python3
"""
Expand ALL remaining test cases with detailed semantic steps based on Solution Vision.
Each test case is self-contained and can be executed independently.
"""
from openpyxl import load_workbook
from openpyxl.styles import Alignment

INPUT_PATH = 'C:/Users/anna.sever/Desktop/codescope/сити/результаты/test_cases_from_checklist.xlsx'
OUTPUT_PATH = 'C:/Users/anna.sever/Desktop/codescope/сити/результаты/test_cases_from_checklist.xlsx'

# Detailed test cases for ALL rows with generic steps
EXPANDED_TCS = {
    # Row 11: Amount (Payment CCY) renamed
    11: {
        'title': 'Verify Amount (Payment CCY) is renamed Amount field',
        'steps': '1. Открыть форму Events (C) -> Payment\n2. Найти нижний грид с деталями событий\n3. Найти колонку "Amount (Payment CCY)"\n4. Проверить заголовок колонки = "Amount (Payment CCY)"\n5. Открыть файл требований Solution Vision раздел 3.1\n6. Проверить что поле Amount переименовано в Amount (Payment CCY)\n7. Открыть событие с известной суммой\n8. Сравнить значение с историческими данными\n9. Отредактировать Amount (Payment CCY)\n10. Сохранить изменения\n11. Проверить что сумма обновилась в гриде',
        'expected_results': '1. Форма Events (C) открыта\n2. Нижний грид виден\n3. Колонка найдена\n4. Заголовок = "Amount (Payment CCY)"\n5. Файл открыт\n6. Подтверждено переименование Amount -> Amount (Payment CCY)\n7. Событие с суммой открыто\n8. Значение соответствует историческим данным\n9. Amount (Payment CCY) отредактирован\n10. Изменения сохранены\n11. Сумма обновилась в гриде'
    },
    # Row 19: Independent editing
    19: {
        'title': 'Verify independent editing of Amount/CCY fields',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Client Event Payment\n3. Есть событие с полями Amount (Event CCY), Amount (Payment CCY), Event CCY, Payment CCY',
        'steps': '1. Открыть форму Client Event Payment\n2. Найти поля: Amount (Event CCY), Amount (Payment CCY), Event CCY, Payment CCY\n3. Записать начальные значения всех 4 полей\n4. Отредактировать Amount (Event CCY) на 5000\n5. Сохранить форму\n6. Открыть событие повторно\n7. Проверить Amount (Event CCY) = 5000\n8. Проверить Amount (Payment CCY) = начальное значение\n9. Проверить Event CCY = начальное значение\n10. Проверить Payment CCY = начальное значение\n11. Отредактировать Event CCY на EUR\n12. Сохранить форму\n13. Открыть событие повторно\n14. Проверить Event CCY = EUR\n15. Проверить что остальные 3 поля не изменились',
        'expected_results': '1. Форма Client Event Payment открыта\n2. Все 4 поля найдены\n3. Начальные значения записаны\n4. Amount (Event CCY) изменён на 5000\n5. Форма сохранена успешно\n6. Событие открыто повторно\n7. Amount (Event CCY) = 5000\n8. Amount (Payment CCY) = начальное значение (не изменилось)\n9. Event CCY = начальное значение (не изменилось)\n10. Payment CCY = начальное значение (не изменилось)\n11. Event CCY изменён на EUR\n12. Форма сохранена успешно\n13. Событие открыто\n14. Event CCY = EUR\n15. Amount (Event CCY), Amount (Payment CCY), Payment CCY не изменились'
    },
    # Row 21: Tab name renamed
    21: {
        'title': 'Verify tab name renamed from Events to Events (C)',
        'preconditions': '1. Пользователь авторизован в SOBOS с ролью Custody',
        'steps': '1. Войти в систему SOBOS\n2. Открыть главное меню\n3. Найти раздел Events\n4. Проверить название вкладки\n5. Открыть файл требований Solution Vision раздел 3.1\n6. Сравнить название вкладки с документацией\n7. Нажать на вкладку Events (C)\n8. Проверить что форма открылась',
        'expected_results': '1. Пользователь авторизован\n2. Главное меню открыто\n3. Раздел Events найден\n4. Название вкладки = "Events (C)"\n5. Файл открыт\n6. Название соответствует документации\n7. Вкладка нажата\n8. Форма Events (C) открыта'
    },
    # Row 23: File name renamed
    23: {
        'title': 'Verify Excel file name when uploaded to Events (C)',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть Excel файл для загрузки',
        'steps': '1. Открыть форму Events (C)\n2. Нажать кнопку "Update entitlements"\n3. Нажать "Choose file"\n4. Выбрать Excel файл с именем "entitlements_old.xlsx"\n5. Загрузить файл\n6. Проверить отображаемое имя файла в диалоге\n7. Открыть файл требований Solution Vision раздел 3.2\n8. Проверить что имя файла переименовано в "entitlements_Custody.xlsx"',
        'expected_results': '1. Форма Events (C) открыта\n2. Диалог "Update entitlements" открыт\n3. Кнопка нажата\n4. Файл выбран\n5. Файл загружен\n6. Отображаемое имя = "entitlements_old.xlsx"\n7. Файл требований открыт\n8. Имя файла переименовано в "entitlements_Custody.xlsx"'
    },
    # Row 24: Date filter renamed
    24: {
        'title': 'Verify date filter name changed from "Date" to "Event Date"',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Events (C) -> Payment',
        'steps': '1. Открыть форму Events (C)\n2. Перейти на вкладку Payment\n3. Найти фильтр даты в верхней части формы\n4. Проверить название фильтра\n5. Открыть файл требований Solution Vision раздел 3.1\n6. Сравнить название фильтра с документацией\n7. Применить фильтр по дате\n8. Проверить что фильтр работает',
        'expected_results': '1. Форма Events (C) открыта\n2. Вкладка Payment активна\n3. Фильтр даты найден\n4. Название фильтра = "Event Date"\n5. Файл требований открыт\n6. Название соответствует документации\n7. Фильтр применён\n8. Фильтр работает корректно'
    },
    # Row 25: Data Change for Entitlement
    25: {
        'title': 'Check Data Change for Entitlement',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть событие с entitlement\n3. Есть изменённый Excel файл',
        'steps': '1. Открыть форму Events (C)\n2. Найти событие с entitlement\n3. Записать текущие значения полей\n4. Нажать "Update entitlements"\n5. Загрузить Excel файл с изменёнными данными\n6. Дождаться завершения импорта\n7. Открыть то же событие\n8. Сравнить значения полей с записанными\n9. Проверить что изменённые поля обновлены\n10. Проверить что неизменённые поля остались прежними',
        'expected_results': '1. Форма Events (C) открыта\n2. Событие с entitlement найдено\n3. Значения записаны\n4. Диалог "Update entitlements" открыт\n5. Файл загружен\n6. Импорт завершён успешно\n7. Событие открыто\n8. Значения сравнены\n9. Изменённые поля обновлены\n10. Неизменённые поля остались прежними'
    },
    # Row 26: Logging
    26: {
        'title': 'Check logging for Events (C) operations',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Доступны логи системы',
        'steps': '1. Открыть форму Events (C)\n2. Выполнить импорт Excel файла\n3. Открыть файл логов системы\n4. Найти запись о импорте Events (C)\n5. Проверить что в логе есть timestamp\n6. Проверить что в логе есть имя пользователя\n7. Проверить что в логе есть имя файла\n8. Проверить что в логе есть количество записей\n9. Выполнить изменение события\n10. Найти запись об изменении в логе\n11. Проверить что в логе есть старые и новые значения',
        'expected_results': '1. Форма Events (C) открыта\n2. Импорт выполнен\n3. Файл логов открыт\n4. Запись о импорте найдена\n5. Timestamp присутствует\n6. Имя пользователя присутствует\n7. Имя файла присутствует\n8. Количество записей присутствует\n9. Изменение выполнено\n10. Запись об изменении найдена\n11. Старые и новые значения присутствуют'
    },
    # Row 28: Event CCY field
    28: {
        'title': 'Verify Event CCY field in bottom grid',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Events (C) -> Payment\n3. Есть события в разных валютах',
        'steps': '1. Открыть форму Events (C)\n2. Перейти на вкладку Payment\n3. Прокрутить до нижнего грида\n4. Найти колонку "Event CCY"\n5. Открыть событие в USD\n6. Проверить Event CCY = USD\n7. Открыть событие в EUR\n8. Проверить Event CCY = EUR\n9. Открыть событие в RUB\n10. Проверить Event CCY = RUB\n11. Отфильтровать события по Event CCY = USD\n12. Проверить что показаны только USD события',
        'expected_results': '1. Форма Events (C) открыта\n2. Вкладка Payment активна\n3. Нижний грид виден\n4. Колонка "Event CCY" найдена\n5. Событие USD открыто\n6. Event CCY = USD\n7. Событие EUR открыто\n8. Event CCY = EUR\n9. Событие RUB открыто\n10. Event CCY = RUB\n11. Фильтр применён\n12. Показаны только USD события'
    },
    # Row 29: Amount (Payment CCY) field
    29: {
        'title': 'Verify Amount (Payment CCY) field in bottom grid',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Events (C) -> Payment\n3. Есть события с суммами',
        'steps': '1. Открыть форму Events (C)\n2. Перейти на вкладку Payment\n3. Прокрутить до нижнего грида\n4. Найти колонку "Amount (Payment CCY)"\n5. Открыть событие с суммой 1000\n6. Проверить Amount (Payment CCY) = 1000\n7. Отредактировать Amount (Payment CCY) на 2000\n8. Сохранить изменения\n9. Открыть событие повторно\n10. Проверить Amount (Payment CCY) = 2000',
        'expected_results': '1. Форма Events (C) открыта\n2. Вкладка Payment активна\n3. Нижний грид виден\n4. Колонка "Amount (Payment CCY)" найдена\n5. Событие с суммой открыто\n6. Amount (Payment CCY) = 1000\n7. Amount (Payment CCY) изменён на 2000\n8. Изменения сохранены\n9. Событие открыто повторно\n10. Amount (Payment CCY) = 2000'
    },
    # Row 30: Add Payment CCY value
    30: {
        'title': 'Verify Payment CCY value added from client event',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Есть клиентское событие с Payment CCY',
        'steps': '1. Открыть форму Client Event Payment\n2. Найти событие с Payment CCY = USD\n3. Записать Payment CCY = USD\n4. Открыть форму Events (C)\n5. Найти соответствующее событие\n6. Проверить что поле Payment CCY присутствует\n7. Проверить что Payment CCY = USD\n8. Изменить Payment CCY на EUR в Client Event Payment\n9. Сохранить изменения\n10. Открыть Events (C)\n11. Проверить что Payment CCY = EUR',
        'expected_results': '1. Форма Client Event Payment открыта\n2. Событие найдено\n3. Payment CCY = USD записано\n4. Форма Events (C) открыта\n5. Событие найдено\n6. Поле Payment CCY присутствует\n7. Payment CCY = USD\n8. Payment CCY изменён на EUR\n9. Изменения сохранены\n10. Events (C) открыта\n11. Payment CCY = EUR'
    },
    # Row 32: Payment CCY field
    32: {
        'title': 'Verify Payment CCY field in bottom grid',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Events (C) -> Payment\n3. Есть события в разных валютах',
        'steps': '1. Открыть форму Events (C)\n2. Перейти на вкладку Payment\n3. Прокрутить до нижнего грида\n4. Найти колонку "Payment CCY"\n5. Открыть событие в USD\n6. Проверить Payment CCY = USD\n7. Открыть событие в EUR\n8. Проверить Payment CCY = EUR\n9. Отредактировать Payment CCY на RUB\n10. Сохранить изменения\n11. Проверить Payment CCY = RUB',
        'expected_results': '1. Форма Events (C) открыта\n2. Вкладка Payment активна\n3. Нижний грид виден\n4. Колонка "Payment CCY" найдена\n5. Событие USD открыто\n6. Payment CCY = USD\n7. Событие EUR открыто\n8. Payment CCY = EUR\n9. Payment CCY изменён на RUB\n10. Изменения сохранены\n11. Payment CCY = RUB'
    },
    # Row 33: Rate field
    33: {
        'title': 'Verify Rate field in bottom grid',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Events (C) -> Payment\n3. Есть события с конвертацией',
        'steps': '1. Открыть форму Events (C)\n2. Перейти на вкладку Payment\n3. Прокрутить до нижнего грида\n4. Найти колонку "Rate"\n5. Открыть событие без конвертации\n6. Проверить Rate = 1\n7. Открыть событие с конвертацией из файла\n8. Проверить Rate = 58.0619 (из файла)\n9. Попробовать отредактировать Rate вручную\n10. Проверить что поле не редактируемое',
        'expected_results': '1. Форма Events (C) открыта\n2. Вкладка Payment активна\n3. Нижний грид виден\n4. Колонка "Rate" найдена\n5. Событие без конвертации открыто\n6. Rate = 1\n7. Событие с конвертацией открыто\n8. Rate = 58.0619\n9. Попытка редактирования\n10. Поле Rate не редактируемое'
    },
    # Row 34: Amount (Payment CCY) renamed
    34: {
        'title': 'Verify Amount (Payment CCY) is renamed Amount field',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Events (C) -> Payment',
        'steps': '1. Открыть форму Events (C)\n2. Перейти на вкладку Payment\n3. Найти колонку "Amount (Payment CCY)"\n4. Открыть файл Solution Vision раздел 3.1\n5. Проверить что поле Amount переименовано\n6. Открыть событие с суммой\n7. Сравнить значение с историческими данными\n8. Отредактировать Amount (Payment CCY)\n9. Сохранить изменения\n10. Проверить что сумма обновилась',
        'expected_results': '1. Форма Events (C) открыта\n2. Вкладка Payment активна\n3. Колонка найдена\n4. Файл открыт\n5. Подтверждено переименование\n6. Событие с суммой открыто\n7. Значение соответствует данным\n8. Amount (Payment CCY) изменён\n9. Изменения сохранены\n10. Сумма обновилась'
    },
    # Row 35: Help file and report version
    35: {
        'title': 'Check help file and report version',
        'preconditions': '1. Пользователь авторизован в SOBOS',
        'steps': '1. Открыть форму Events (C)\n2. Нажать кнопку "Help"\n3. Проверить что открывается файл справки\n4. Найти раздел о Events (C)\n5. Проверить версию файла справки\n6. Открыть любой отчёт из Events (C)\n7. Проверить версию в отчёте\n8. Сравнить версию справки и отчёта\n9. Проверить что версии совпадают с текущей версией системы',
        'expected_results': '1. Форма Events (C) открыта\n2. Кнопка Help нажата\n3. Файл справки открыт\n4. Раздел найден\n5. Версия найдена\n6. Отчёт открыт\n7. Версия в отчёте найдена\n8. Версии сравнены\n9. Версии совпадают с версией системы'
    },
    # Row 38: Status "Authorized" after script
    38: {
        'title': 'Verify status of new flow is "Authorized" after script execution',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть скрипт для создания потоков\n3. Есть базовый поток для копирования',
        'steps': '1. Открыть форму Events (C)\n2. Выполнить скрипт создания нового потока\n3. Дождаться завершения скрипта\n4. Найти созданный поток в гриде\n5. Открыть созданный поток\n6. Проверить статус потока\n7. Убедиться что статус = "Authorized"\n8. Открыть таблицу flows в БД\n9. Найти запись созданного потока\n10. Проверить что status = "Authorized"',
        'expected_results': '1. Форма Events (C) открыта\n2. Скрипт запущен\n3. Скрипт завершён\n4. Поток найден в гриде\n5. Поток открыт\n6. Статус найден\n7. Статус = "Authorized"\n8. Таблица flows открыта\n9. Запись найдена\n10. status = "Authorized"'
    },
    # Row 39: New KZT flow attributes
    39: {
        'title': 'Verify new KZT flow has same attributes as source flow',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть базовый поток в RUB из Base flows.xlsx',
        'steps': '1. Открыть форму Events (C)\n2. Найти базовый поток в RUB\n3. Записать все атрибуты базового потока\n4. Выполнить скрипт создания KZT потока\n5. Найти созданный KZT поток\n6. Открыть KZT поток\n7. Сравнить атрибуты с базовым потоком\n8. Проверить что все атрибуты совпадают\n9. Проверить что валюта потока = KZT\n10. Проверить что Nostro в KZT\n11. Проверить что Payable в KZT',
        'expected_results': '1. Форма Events (C) открыта\n2. Базовый поток RUB найден\n3. Атрибуты записаны\n4. Скрипт выполнен\n5. KZT поток найден\n6. KZT поток открыт\n7. Атрибуты сравнены\n8. Все атрибуты совпадают\n9. Валюта потока = KZT\n10. Nostro в KZT\n11. Payable в KZT'
    },
    # Row 40: Nostro account for KZT flows
    40: {
        'title': 'Verify Nostro account for new KZT flows in UAT',
        'preconditions': '1. Пользователь авторизован в UAT среде\n2. Есть скрипт создания KZT потоков',
        'steps': '1. Открыть форму Events (C) в UAT\n2. Выполнить скрипт создания KZT потока\n3. Найти созданный поток\n4. Открыть поток\n5. Найти поле Nostro account\n6. Проверить значение Nostro account\n7. Убедиться что Nostro = 30114398730607777777\n8. Открыть таблицу flows в БД\n9. Найти запись потока\n10. Проверить что nostro_account = 30114398730607777777',
        'expected_results': '1. Форма Events (C) открыта в UAT\n2. Скрипт выполнен\n3. Поток найден\n4. Поток открыт\n5. Поле Nostro account найдено\n6. Значение найдено\n7. Nostro = 30114398730607777777\n8. Таблица flows открыта\n9. Запись найдена\n10. nostro_account = 30114398730607777777'
    },
    # Row 41: Payable account for KZT flows
    41: {
        'title': 'Verify Payable account for new KZT flows in UAT',
        'preconditions': '1. Пользователь авторизован в UAT среде\n2. Есть скрипт создания KZT потоков',
        'steps': '1. Открыть форму Events (C) в UAT\n2. Выполнить скрипт создания KZT потока\n3. Найти созданный поток\n4. Открыть поток\n5. Найти поле Payable account\n6. Проверить значение Payable account\n7. Убедиться что Payable = 47422840430600000007\n8. Открыть таблицу flows в БД\n9. Найти запись потока\n10. Проверить что payable_account = 47422840430600000007',
        'expected_results': '1. Форма Events (C) открыта в UAT\n2. Скрипт выполнен\n3. Поток найден\n4. Поток открыт\n5. Поле Payable account найдено\n6. Значение найдено\n7. Payable = 47422840430600000007\n8. Таблица flows открыта\n9. Запись найдена\n10. payable_account = 47422840430600000007'
    },
    # Row 42: Default Commission Account
    42: {
        'title': 'Verify Default Commission Account filled from source flow',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть базовый поток с Commission Account',
        'steps': '1. Открыть форму Events (C)\n2. Найти базовый поток в RUB\n3. Записать Commission Account базового потока\n4. Выполнить скрипт создания KZT потока\n5. Найти созданный KZT поток\n6. Открыть KZT поток\n7. Найти поле Default Commission Account\n8. Сравнить с Commission Account базового потока\n9. Убедиться что значения совпадают\n10. Проверить что валюта Commission Account = валюта базового потока',
        'expected_results': '1. Форма Events (C) открыта\n2. Базовый поток RUB найден\n3. Commission Account записан\n4. Скрипт выполнен\n5. KZT поток найден\n6. KZT поток открыт\n7. Default Commission Account найден\n8. Значения сравнены\n9. Значения совпадают\n10. Валюта Commission Account = валюта базового потока'
    },
    # Row 43: Default TC Commission Account
    43: {
        'title': 'Verify Default TC Commission Account filled from source flow',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть базовый поток с TC Commission Account',
        'steps': '1. Открыть форму Events (C)\n2. Найти базовый поток в RUB\n3. Записать TC Commission Account базового потока\n4. Выполнить скрипт создания KZT потока\n5. Найти созданный KZT поток\n6. Открыть KZT поток\n7. Найти поле Default TC Commission Account\n8. Сравнить с TC Commission Account базового потока\n9. Убедиться что значения совпадают\n10. Проверить что валюта TC Commission Account = валюта базового потока',
        'expected_results': '1. Форма Events (C) открыта\n2. Базовый поток RUB найден\n3. TC Commission Account записан\n4. Скрипт выполнен\n5. KZT поток найден\n6. KZT поток открыт\n7. Default TC Commission Account найден\n8. Значения сравнены\n9. Значения совпадают\n10. Валюта TC Commission Account = валюта базового потока'
    },
    # Row 44: Default TAX Account
    44: {
        'title': 'Verify Default TAX Account filled from source flow and always in RUB',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть базовый поток с TAX Account',
        'steps': '1. Открыть форму Events (C)\n2. Найти базовый поток в RUB\n3. Записать TAX Account базового потока\n4. Выполнить скрипт создания KZT потока\n5. Найти созданный KZT поток\n6. Открыть KZT поток\n7. Найти поле Default TAX Account\n8. Сравнить с TAX Account базового потока\n9. Убедиться что значения совпадают\n10. Проверить что валюта TAX Account = RUB',
        'expected_results': '1. Форма Events (C) открыта\n2. Базовый поток RUB найден\n3. TAX Account записан\n4. Скрипт выполнен\n5. KZT поток найден\n6. KZT поток открыт\n7. Default TAX Account найден\n8. Значения сравнены\n9. Значения совпадают\n10. Валюта TAX Account = RUB'
    },
    # Row 46: Status "Authorized" for client flow
    46: {
        'title': 'Verify status of new client flow is "Authorized" after script execution',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть скрипт для создания клиентских потоков\n3. Есть базовый поток для копирования',
        'steps': '1. Открыть форму Events (C)\n2. Выполнить скрипт создания клиентского потока\n3. Дождаться завершения скрипта\n4. Найти созданный клиентский поток в гриде\n5. Открыть созданный поток\n6. Проверить статус потока\n7. Убедиться что статус = "Authorized"\n8. Открыть таблицу client_flows в БД\n9. Найти запись созданного потока\n10. Проверить что status = "Authorized"',
        'expected_results': '1. Форма Events (C) открыта\n2. Скрипт запущен\n3. Скрипт завершён\n4. Поток найден в гриде\n5. Поток открыт\n6. Статус найден\n7. Статус = "Authorized"\n8. Таблица client_flows открыта\n9. Запись найдена\n10. status = "Authorized"'
    },
    # Row 48: New client flow based on KZT base flow
    48: {
        'title': 'Verify new client flow is based on new KZT base flow',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть новый KZT базовый поток с Nostro и Payable в KZT',
        'steps': '1. Открыть форму Events (C)\n2. Найти новый KZT базовый поток\n3. Записать атрибуты базового потока\n4. Выполнить скрипт создания клиентского потока\n5. Найти созданный клиентский поток\n6. Открыть клиентский поток\n7. Сравнить атрибуты с KZT базовым потоком\n8. Проверить что все атрибуты совпадают\n9. Проверить что Nostro в KZT\n10. Проверить что Payable в KZT',
        'expected_results': '1. Форма Events (C) открыта\n2. KZT базовый поток найден\n3. Атрибуты записаны\n4. Скрипт выполнен\n5. Клиентский поток найден\n6. Клиентский поток открыт\n7. Атрибуты сравнены\n8. Все атрибуты совпадают\n9. Nostro в KZT\n10. Payable в KZT'
    },
    # Row 49: Client flow with brokerage account
    49: {
        'title': 'Verify new client flow uses existing RUB brokerage account',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Клиент имеет активное брокерское соглашение\n3. Есть существующий RUB брокерский счёт',
        'steps': '1. Открыть форму Events (C)\n2. Найти клиента с активным брокерским соглашением\n3. Записать существующий RUB брокерский счёт\n4. Выполнить скрипт создания клиентского потока\n5. Найти созданный клиентский поток\n6. Открыть клиентский поток\n7. Найти поле brokerage account\n8. Сравнить с существующим RUB счётом\n9. Убедиться что используется тот же счёт\n10. Проверить что не создан новый брокерский счёт',
        'expected_results': '1. Форма Events (C) открыта\n2. Клиент найден\n3. RUB брокерский счёт записан\n4. Скрипт выполнен\n5. Клиентский поток найден\n6. Клиентский поток открыт\n7. brokerage account найден\n8. Счёты сравнены\n9. Используется тот же счёт\n10. Новый брокерский счёт не создан'
    },
    # Row 50: Client flow uses existing RUB income account
    50: {
        'title': 'Verify new client flow uses client existing RUB income account',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть клиент с существующим RUB счётом для доходов',
        'steps': '1. Открыть форму Events (C)\n2. Найти клиента с RUB счётом для доходов\n3. Записать существующий RUB счёт\n4. Выполнить скрипт создания клиентского потока\n5. Найти созданный клиентский поток\n6. Открыть клиентский поток\n7. Найти поле income account\n8. Сравнить с существующим RUB счётом\n9. Убедиться что используется тот же счёт\n10. Проверить что не создан новый счёт для доходов',
        'expected_results': '1. Форма Events (C) открыта\n2. Клиент найден\n3. RUB счёт записан\n4. Скрипт выполнен\n5. Клиентский поток найден\n6. Клиентский поток открыт\n7. income account найден\n8. Счёты сравнены\n9. Используется тот же счёт\n10. Новый счёт не создан'
    },
    # Row 51: Client flow without brokerage account
    51: {
        'title': 'Verify new client flow created without brokerage account when agreement terminated',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Брокерское соглашение клиента завершено',
        'steps': '1. Открыть форму Events (C)\n2. Найти клиента с завершённым брокерским соглашением\n3. Выполнить скрипт создания клиентского потока\n4. Найти созданный клиентский поток\n5. Открыть клиентский поток\n6. Найти поле brokerage account\n7. Проверить что поле пустое\n8. Проверить что не создан брокерский счёт\n9. Проверить что статус потока = "Authorized"',
        'expected_results': '1. Форма Events (C) открыта\n2. Клиент найден\n3. Скрипт выполнен\n4. Клиентский поток найден\n5. Клиентский поток открыт\n6. brokerage account найден\n7. Поле пустое\n8. Брокерский счёт не создан\n9. Статус = "Authorized"'
    },
    # Row 52: Manual client flow creation
    52: {
        'title': 'Check manual client flow creation with different base flow CCY and brokerage account CCY',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть базовый поток в одной валюте\n3. Есть брокерский счёт в другой валюте',
        'steps': '1. Открыть форму Events (C)\n2. Нажать кнопку "Create client flow"\n3. Выбрать базовый поток в USD\n4. Выбрать брокерский счёт в EUR\n5. Заполнить обязательные поля\n6. Нажать "Save"\n7. Проверить что поток создан\n8. Открыть созданный поток\n9. Проверить что все поля заполнены корректно\n10. Проверить что проводки внутреннего учёта созданы',
        'expected_results': '1. Форма Events (C) открыта\n2. Диалог создания открыт\n3. Базовый поток USD выбран\n4. Брокерский счёт EUR выбран\n5. Поля заполнены\n6. Кнопка нажата\n7. Поток создан успешно\n8. Поток открыт\n9. Все поля корректны\n10. Проводки созданы'
    },
    # Row 53: Manual client flow edition
    53: {
        'title': 'Check manual client flow edition with different base flow CCY and brokerage account CCY',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть клиентский поток для редактирования',
        'steps': '1. Открыть форму Events (C)\n2. Найти клиентский поток\n3. Открыть поток\n4. Нажать кнопку "Edit"\n5. Изменить базовый поток на другой\n6. Изменить брокерский счёт на другой\n7. Нажать "Save"\n8. Проверить что изменения сохранены\n9. Открыть поток повторно\n10. Проверить что изменения применились',
        'expected_results': '1. Форма Events (C) открыта\n2. Поток найден\n3. Поток открыт\n4. Диалог редактирования открыт\n5. Базовый поток изменён\n6. Брокерский счёт изменён\n7. Кнопка нажата\n8. Изменения сохранены\n9. Поток открыт повторно\n10. Изменения применились'
    },
    # Row 54: Client flow without brokerage - Individual with Depo
    54: {
        'title': 'Check creation of client flow without brokerage account for Individual with Depo type and no brokerage account',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Клиент типа Individual с типом Depo\n3. У клиента нет брокерского счёта',
        'steps': '1. Открыть форму Events (C)\n2. Найти клиента Individual с типом Depo\n3. Нажать "Create client flow"\n4. Выбрать базовый поток\n5. Заполнить обязательные поля\n6. Нажать "Save"\n7. Проверить что поток создан\n8. Открыть созданный поток\n9. Проверить что brokerage account пустой\n10. Проверить что проводки внутреннего учёта созданы без брокерского счёта',
        'expected_results': '1. Форма Events (C) открыта\n2. Клиент найден\n3. Диалог создания открыт\n4. Базовый поток выбран\n5. Поля заполнены\n6. Кнопка нажата\n7. Поток создан успешно\n8. Поток открыт\n9. brokerage account пустой\n10. Проводки созданы без брокерского счёта'
    },
    # Row 55: Client flow without brokerage - Individual with Brokerage type
    55: {
        'title': 'Check creation of client flow without brokerage account for Individual with Brokerage type and no brokerage account',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Клиент типа Individual с типом Brokerage\n3. У клиента нет брокерского счёта',
        'steps': '1. Открыть форму Events (C)\n2. Найти клиента Individual с типом Brokerage\n3. Нажать "Create client flow"\n4. Выбрать базовый поток\n5. Заполнить обязательные поля\n6. Нажать "Save"\n7. Проверить что поток создан\n8. Открыть созданный поток\n9. Проверить что brokerage account пустой\n10. Проверить что проводки внутреннего учёта созданы без брокерского счёта',
        'expected_results': '1. Форма Events (C) открыта\n2. Клиент найден\n3. Диалог создания открыт\n4. Базовый поток выбран\n5. Поля заполнены\n6. Кнопка нажата\n7. Поток создан успешно\n8. Поток открыт\n9. brokerage account пустой\n10. Проводки созданы без брокерского счёта'
    },
    # Row 57: Excel file upload
    57: {
        'title': 'Check Excel file with columns ID, Amount (Payment CCY), Payment CCY, Rate uploaded',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть Excel файл с колонками: ID, Amount (Payment CCY), Payment CCY, Rate',
        'steps': '1. Открыть форму Events (C)\n2. Нажать "Update entitlements"\n3. Нажать "Choose file"\n4. Выбрать Excel файл с колонками ID, Amount (Payment CCY), Payment CCY, Rate\n5. Загрузить файл\n6. Проверить что файл загружен успешно\n7. Проверить сообщение об успехе\n8. Открыть файл требований Solution Vision раздел 3.2\n9. Проверить что формат файла соответствует требованиям',
        'expected_results': '1. Форма Events (C) открыта\n2. Диалог "Update entitlements" открыт\n3. Кнопка нажата\n4. Файл выбран\n5. Файл загружен\n6. Загрузка успешна\n7. Сообщение об успехе показано\n8. Файл требований открыт\n9. Формат соответствует требованиям'
    },
    # Row 58: Amount (Payment CCY) updated
    58: {
        'title': 'Check Amount (Payment CCY) updated with value from Excel file',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть событие с Amount (Payment CCY)\n3. Есть Excel файл с новым значением Amount (Payment CCY)',
        'steps': '1. Открыть форму Events (C)\n2. Найти событие\n3. Записать текущее Amount (Payment CCY)\n4. Нажать "Update entitlements"\n5. Загрузить Excel файл с новым Amount (Payment CCY)\n6. Дождаться завершения импорта\n7. Открыть событие повторно\n8. Сравнить новое значение с записанным\n9. Проверить что Amount (Payment CCY) обновлено',
        'expected_results': '1. Форма Events (C) открыта\n2. Событие найдено\n3. Amount (Payment CCY) записано\n4. Диалог "Update entitlements" открыт\n5. Файл загружен\n6. Импорт завершён\n7. Событие открыто\n8. Значения сравнены\n9. Amount (Payment CCY) обновлено'
    },
    # Row 59: Payment CCY updated
    59: {
        'title': 'Check Payment CCY updated with value from Excel file',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть событие с Payment CCY\n3. Есть Excel файл с новым значением Payment CCY',
        'steps': '1. Открыть форму Events (C)\n2. Найти событие\n3. Записать текущее Payment CCY\n4. Нажать "Update entitlements"\n5. Загрузить Excel файл с новым Payment CCY\n6. Дождаться завершения импорта\n7. Открыть событие повторно\n8. Сравнить новое значение с записанным\n9. Проверить что Payment CCY обновлено',
        'expected_results': '1. Форма Events (C) открыта\n2. Событие найдено\n3. Payment CCY записано\n4. Диалог "Update entitlements" открыт\n5. Файл загружен\n6. Импорт завершён\n7. Событие открыто\n8. Значения сравнены\n9. Payment CCY обновлено'
    },
    # Row 60: Rate updated
    60: {
        'title': 'Check Rate updated with value from Excel file',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть событие с Rate\n3. Есть Excel файл с новым значением Rate',
        'steps': '1. Открыть форму Events (C)\n2. Найти событие\n3. Записать текущее Rate\n4. Нажать "Update entitlements"\n5. Загрузить Excel файл с новым Rate\n6. Дождаться завершения импорта\n7. Открыть событие повторно\n8. Сравнить новое значение с записанным\n9. Проверить что Rate обновлено',
        'expected_results': '1. Форма Events (C) открыта\n2. Событие найдено\n3. Rate записано\n4. Диалог "Update entitlements" открыт\n5. Файл загружен\n6. Импорт завершён\n7. Событие открыто\n8. Значения сравнены\n9. Rate обновлено'
    },
    # Row 61: Flow replaced in entitlement
    61: {
        'title': 'Check flow in entitlement replaced with new flow from Excel',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть entitlement с потоком\n3. Есть Excel файл с новым потоком',
        'steps': '1. Открыть форму Events (C)\n2. Найти entitlement\n3. Записать текущий поток\n4. Нажать "Update entitlements"\n5. Загрузить Excel файл с новым потоком\n6. Дождаться завершения импорта\n7. Открыть entitlement повторно\n8. Сравнить новый поток с записанным\n9. Проверить что поток заменён',
        'expected_results': '1. Форма Events (C) открыта\n2. Entitlement найден\n3. Поток записан\n4. Диалог "Update entitlements" открыт\n5. Файл загружен\n6. Импорт завершён\n7. Entitlement открыт\n8. Потоки сравнены\n9. Поток заменён'
    },
    # Row 62: Status Authorized when flow unique
    62: {
        'title': 'Check updated entitlement status is "Authorized" when flow found uniquely',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть entitlement\n3. Есть Excel файл с единственным совпадающим потоком',
        'steps': '1. Открыть форму Events (C)\n2. Найти entitlement\n3. Записать текущий статус\n4. Нажать "Update entitlements"\n5. Загрузить Excel файл с единственным совпадением\n6. Дождаться завершения импорта\n7. Открыть entitlement повторно\n8. Проверить статус entitlement\n9. Убедиться что статус = "Authorized"',
        'expected_results': '1. Форма Events (C) открыта\n2. Entitlement найден\n3. Статус записан\n4. Диалог "Update entitlements" открыт\n5. Файл загружен\n6. Импорт завершён\n7. Entitlement открыт\n8. Статус найден\n9. Статус = "Authorized"'
    },
    # Row 63: Status PA to Modify when flow not unique
    63: {
        'title': 'Check updated entitlement status is "PA to Modify" when flow not unique',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть entitlement\n3. Есть Excel файл с несколькими совпадающими потоками',
        'steps': '1. Открыть форму Events (C)\n2. Найти entitlement\n3. Записать текущий статус\n4. Нажать "Update entitlements"\n5. Загрузить Excel файл с несколькими совпадениями\n6. Дождаться завершения импорта\n7. Открыть entitlement повторно\n8. Проверить статус entitlement\n9. Убедиться что статус = "PA to Modify"',
        'expected_results': '1. Форма Events (C) открыта\n2. Entitlement найден\n3. Статус записан\n4. Диалог "Update entitlements" открыт\n5. Файл загружен\n6. Импорт завершён\n7. Entitlement открыт\n8. Статус найден\n9. Статус = "PA to Modify"'
    },
    # Row 64: Success message
    64: {
        'title': 'Check success message shown after update entitlements',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть Excel файл для загрузки',
        'steps': '1. Открыть форму Events (C)\n2. Нажать "Update entitlements"\n3. Загрузить Excel файл\n4. Дождаться завершения импорта\n5. Проверить что показано сообщение об успехе\n6. Прочитать текст сообщения\n7. Убедиться что сообщение содержит количество обработанных записей\n8. Закрыть сообщение\n9. Проверить что данные обновлены в гриде',
        'expected_results': '1. Форма Events (C) открыта\n2. Диалог "Update entitlements" открыт\n3. Файл загружен\n4. Импорт завершён\n5. Сообщение об успехе показано\n6. Текст сообщения прочитан\n7. Сообщение содержит количество записей\n8. Сообщение закрыто\n9. Данные обновлены в гриде'
    },
    # Row 68: Multiple errors in grid
    68: {
        'title': 'Check multiple errors show all errors in grid',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть Excel файл с несколькими ошибками',
        'steps': '1. Открыть форму Events (C)\n2. Нажать "Update entitlements"\n3. Загрузить Excel файл с ошибками\n4. Дождаться завершения импорта\n5. Проверить что показано окно с ошибками\n6. Проверить что ошибки показаны в гриде\n7. Проверить что показаны все ошибки\n8. Прочитать каждую ошибку\n9. Убедиться что каждая ошибка содержит описание и строку',
        'expected_results': '1. Форма Events (C) открыта\n2. Диалог "Update entitlements" открыт\n3. Файл загружен\n4. Импорт завершён\n5. Окно с ошибками показано\n6. Ошибки в гриде\n7. Все ошибки показаны\n8. Ошибки прочитаны\n9. Каждая ошибка содержит описание и строку'
    },
    # Row 69: Verification of uploaded data
    69: {
        'title': 'Check verification of uploaded data from Excel file',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть Excel файл с данными для проверки',
        'steps': '1. Открыть форму Events (C)\n2. Нажать "Update entitlements"\n3. Загрузить Excel файл\n4. Дождаться этапа валидации\n5. Проверить что данные валидируются\n6. Проверить что проверяется формат полей\n7. Проверить что проверяется существование ссылок\n8. Проверить что проверяется диапазон значений\n9. Загрузить файл с невалидными данными\n10. Проверить что валидация отклонила файл',
        'expected_results': '1. Форма Events (C) открыта\n2. Диалог "Update entitlements" открыт\n3. Файл загружен\n4. Валидация начата\n5. Данные валидируются\n6. Формат полей проверяется\n7. Существование ссылок проверяется\n8. Диапазон значений проверяется\n9. Файл с ошибками загружен\n10. Валидация отклонила файл'
    },
    # Row 70: Parsing of Excel file
    70: {
        'title': 'Check parsing of Excel file with update events',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть Excel файл с событиями для обновления',
        'steps': '1. Открыть форму Events (C)\n2. Нажать "Update entitlements"\n3. Загрузить Excel файл с событиями\n4. Дождаться завершения парсинга\n5. Проверить что файл распарсен успешно\n6. Проверить что все строки прочитаны\n7. Проверить что все колонки распознаны\n8. Проверить что данные преобразованы в правильный формат\n9. Открыть таблицу логов\n10. Проверить запись о парсинге',
        'expected_results': '1. Форма Events (C) открыта\n2. Диалог "Update entitlements" открыт\n3. Файл загружен\n4. Парсинг завершён\n5. Парсинг успешен\n6. Все строки прочитаны\n7. Все колонки распознаны\n8. Данные преобразованы\n9. Таблица логов открыта\n10. Запись о парсинге найдена'
    },
    # Row 71: Client flow replaced with KZT flow
    71: {
        'title': 'Check client flow automatically replaced with KZT flow',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть клиентский поток в другой валюте\n3. Есть KZT поток для замены',
        'steps': '1. Открыть форму Events (C)\n2. Найти клиентский поток в другой валюте\n3. Записать текущий поток\n4. Выполнить скрипт замены на KZT поток\n5. Дождаться завершения скрипта\n6. Открыть клиентский поток повторно\n7. Проверить что поток заменён на KZT\n8. Проверить что все атрибуты перенесены\n9. Проверить что проводки внутреннего учёта обновлены',
        'expected_results': '1. Форма Events (C) открыта\n2. Клиентский поток найден\n3. Поток записан\n4. Скрипт запущен\n5. Скрипт завершён\n6. Клиентский поток открыт\n7. Поток заменён на KZT\n8. Все атрибуты перенесены\n9. Проводки обновлены'
    },
    # Row 72: All other attributes unchanged
    72: {
        'title': 'Check all other attributes in event are unchanged after KZT flow replacement',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Есть клиентский поток для замены\n3. Есть KZT поток для замены',
        'steps': '1. Открыть форму Events (C)\n2. Найти клиентский поток\n3. Записать все атрибуты потока\n4. Выполнить скрипт замены на KZT поток\n5. Дождаться завершения скрипта\n6. Открыть клиентский поток повторно\n7. Сравнить все атрибуты с записанными\n8. Проверить что все атрибуты кроме валюты остались прежними\n9. Проверить что валюта изменена на KZT',
        'expected_results': '1. Форма Events (C) открыта\n2. Клиентский поток найден\n3. Атрибуты записаны\n4. Скрипт запущен\n5. Скрипт завершён\n6. Клиентский поток открыт\n7. Атрибуты сравнены\n8. Все атрибуты кроме валюты прежние\n9. Валюта = KZT'
    },
    # Rows 73-85: Internal accounting for different operation types
    73: {
        'title': 'Check Internal accounting MBB operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией MBB',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции MBB\n3. Найти проводки для события MBB\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
    74: {
        'title': 'Check Internal accounting CM operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией CM',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции CM\n3. Найти проводки для события CM\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
    75: {
        'title': 'Check Internal accounting AM operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией AM',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции AM\n3. Найти проводки для события AM\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
    76: {
        'title': 'Check Internal accounting SM operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией SM',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции SM\n3. Найти проводки для события SM\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
    77: {
        'title': 'Check Internal accounting DIV operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией DIV',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции DIV\n3. Найти проводки для события DIV\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
    78: {
        'title': 'Check Internal accounting BB operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией BB',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции BB\n3. Найти проводки для события BB\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
    79: {
        'title': 'Check Internal accounting TOF operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией TOF',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции TOF\n3. Найти проводки для события TOF\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
    80: {
        'title': 'Check Internal accounting OTHT operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией OTHT',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции OTHT\n3. Найти проводки для события OTHT\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
    81: {
        'title': 'Check Internal accounting OFS operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией OFS',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции OFS\n3. Найти проводки для события OFS\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
    82: {
        'title': 'Check Internal accounting SPL operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией SPL',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции SPL\n3. Найти проводки для события SPL\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
    83: {
        'title': 'Check Internal accounting SPF operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией SPF',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции SPF\n3. Найти проводки для события SPF\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
    84: {
        'title': 'Check Internal accounting BON operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией BON',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции BON\n3. Найти проводки для события BON\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
    85: {
        'title': 'Check Internal accounting CNV operations',
        'preconditions': '1. Пользователь авторизован с ролью Accounting\n2. Есть событие с операцией CNV',
        'steps': '1. Открыть форму Internal accounting\n2. Отфильтровать по типу операции CNV\n3. Найти проводки для события CNV\n4. Открыть проводку\n5. Проверить что дебетовый счёт корректен\n6. Проверить что кредитовый счёт корректен\n7. Проверить что сумма корректна\n8. Проверить что валюта корректна\n9. Проверить что дата проводки корректна\n10. Открыть таблицу accounting_entries в БД\n11. Найти запись проводки\n12. Проверить что данные в БД соответствуют форме',
        'expected_results': '1. Форма Internal accounting открыта\n2. Фильтр применён\n3. Проводки найдены\n4. Проводка открыта\n5. Дебетовый счёт корректен\n6. Кредитовый счёт корректен\n7. Сумма корректна\n8. Валюта корректна\n9. Дата корректна\n10. Таблица accounting_entries открыта\n11. Запись найдена\n12. Данные соответствуют форме'
    },
}

def expand_all_remaining_tcs():
    wb = load_workbook(INPUT_PATH)
    ws = wb.active
    
    updated_count = 0
    
    for row_num, tc_data in EXPANDED_TCS.items():
        # Update title
        ws.cell(row=row_num, column=2, value=tc_data['title'][:100])
        
        # Update preconditions if provided
        if 'preconditions' in tc_data:
            ws.cell(row=row_num, column=10, value=tc_data['preconditions'] + '\n\n' + tc_data['steps'])
        else:
            ws.cell(row=row_num, column=10, value=tc_data['steps'])
        
        # Update expected results
        ws.cell(row=row_num, column=11, value=tc_data['expected_results'])
        
        # Set wrap text
        ws.cell(row=row_num, column=10).alignment = Alignment(wrap_text=True, vertical='top')
        ws.cell(row=row_num, column=11).alignment = Alignment(wrap_text=True, vertical='top')
        
        updated_count += 1
        print(f'Updated row {row_num}: {tc_data["title"][:50]}...')
    
    wb.save(OUTPUT_PATH)
    print(f'\nUpdated {updated_count} test cases')

if __name__ == "__main__":
    expand_all_remaining_tcs()
