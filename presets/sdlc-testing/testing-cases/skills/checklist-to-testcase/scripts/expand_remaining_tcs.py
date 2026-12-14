#!/usr/bin/env python3
"""
Expand remaining test cases with detailed semantic steps based on Solution Vision.
Each test case is self-contained and can be executed independently.
"""
from openpyxl import load_workbook
from openpyxl.styles import Alignment

INPUT_PATH = 'C:/Users/anna.sever/Desktop/codescope/сити/результаты/test_cases_from_checklist.xlsx'
OUTPUT_PATH = 'C:/Users/anna.sever/Desktop/codescope/сити/результаты/test_cases_from_checklist.xlsx'

# Detailed test cases for remaining rows
EXPANDED_TCS = {
    # Row 7: TC-TEST-CASES-007 - Amount (Event CCY) column
    'Amount (Event CCY)': {
        'row': 7,
        'title': 'Verify Amount (Event CCY) column in bottom grid',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. В системе есть события с данными (импортированы из DEPOX или созданы вручную)\n3. Открыта форма Events (C) -> Payment',
        'steps': '1. Открыть форму Events (C) в SOBOS\n2. Перейти на вкладку Payment\n3. Прокрутить до нижнего грида с деталями событий\n4. Найти колонку с заголовком "Amount (Event CCY)"\n5. Открыть событие с известной суммой (например, DIV 1000 USD)\n6. Проверить значение в колонке Amount (Event CCY)\n7. Сравнить значение с Amount (Payment CCY)\n8. Отфильтровать события по валюте USD\n9. Проверить что колонка Amount (Event CCY) отображает суммы в USD\n10. Изменить значение Amount (Event CCY) для одного события\n11. Сохранить изменения\n12. Проверить что значение сохранилось',
        'expected_results': '1. Форма Events (C) открыта\n2. Вкладка Payment активна\n3. Нижний грид виден с данными\n4. Колонка "Amount (Event CCY)" присутствует в гриде\n5. Событие с суммой открыто\n6. Amount (Event CCY) = 1000 (исходная сумма из DEPOX)\n7. По умолчанию Amount (Event CCY) = Amount (Payment CCY)\n8. Фильтр применён, показаны события USD\n9. Amount (Event CCY) отображает суммы в валюте события (USD)\n10. Значение Amount (Event CCY) изменено успешно\n11. Изменения сохранены\n12. Значение Amount (Event CCY) = новое значение'
    },
    # Row 8: TC-TEST-CASES-008 - Event CCY column
    'Event CCY': {
        'row': 8,
        'title': 'Verify Event CCY column in bottom grid',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Events (C) -> Payment\n3. Есть события в разных валютах (USD, EUR, RUB)',
        'steps': '1. Открыть форму Events (C)\n2. Перейти на вкладку Payment\n3. Прокрутить до нижнего грида\n4. Найти колонку "Event CCY"\n5. Открыть событие в валюте USD\n6. Проверить значение Event CCY = USD\n7. Открыть событие в валюте EUR\n8. Проверить значение Event CCY = EUR\n9. Открыть событие в валюте RUB\n10. Проверить значение Event CCY = RUB\n11. Отредактировать поле Event CCY для события\n12. Сохранить изменения\n13. Проверить что валюта изменилась',
        'expected_results': '1. Форма Events (C) открыта\n2. Вкладка Payment активна\n3. Нижний грид виден\n4. Колонка "Event CCY" присутствует\n5. Событие USD открыто\n6. Event CCY = USD\n7. Событие EUR открыто\n8. Event CCY = EUR\n9. Событие RUB открыто\n10. Event CCY = RUB\n11. Поле Event CCY отредактировано\n12. Изменения сохранены\n13. Event CCY = новая валюта'
    },
    # Row 9: TC-TEST-CASES-009 - Rate column
    'Rate': {
        'row': 9,
        'title': 'Verify Rate column in bottom grid',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Events (C) -> Payment\n3. Есть события без конвертации (Rate = 1)\n4. Есть события с конвертацией из файла (Rate != 1)',
        'steps': '1. Открыть форму Events (C)\n2. Перейти на вкладку Payment\n3. Прокрутить до нижнего грида\n4. Найти колонку "Rate"\n5. Открыть событие без конвертации\n6. Проверить что Rate = 1\n7. Открыть событие, импортированное из файла с конвертацией\n8. Проверить что Rate = курс из файла (например, 58.0619)\n9. Создать событие вручную с указанием Rate\n10. Проверить что Rate сохранился\n11. Попробовать отредактировать Rate вручную\n12. Проверить что поле не редактируемое (или редактируемое только при импорте)',
        'expected_results': '1. Форма Events (C) открыта\n2. Вкладка Payment активна\n3. Нижний грид виден\n4. Колонка "Rate" присутствует\n5. Событие без конвертации открыто\n6. Rate = 1 (по умолчанию)\n7. Событие с конвертацией открыто\n8. Rate = курс из файла (58.0619)\n9. Событие создано\n10. Rate сохранён корректно\n11. Поле Rate недоступно для ручного редактирования\n12. Rate = курс из файла, не редактируется вручную'
    },
    # Row 10: TC-TEST-CASES-010 - Amount (Payment CCY) column
    'Amount (Payment CCY)': {
        'row': 10,
        'title': 'Verify Amount (Payment CCY) column - renamed Amount field',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Events (C) -> Payment\n3. Есть события с суммами',
        'steps': '1. Открыть форму Events (C)\n2. Перейти на вкладку Payment\n3. Прокрутить до нижнего грида\n4. Найти колонку "Amount (Payment CCY)"\n5. Проверить что это переименованное поле Amount\n6. Открыть событие с известной суммой\n7. Сравнить значение с историческими данными (если есть)\n8. Отредактировать Amount (Payment CCY)\n9. Сохранить изменения\n10. Проверить что сумма обновилась\n11. Проверить что проводки внутреннего учёта используют Amount (Payment CCY)',
        'expected_results': '1. Форма Events (C) открыта\n2. Вкладка Payment активна\n3. Нижний грид виден\n4. Колонка "Amount (Payment CCY)" присутствует\n5. Это переименованное поле Amount (старое название = Amount)\n6. Событие с суммой открыто\n7. Значение соответствует историческим данным\n8. Amount (Payment CCY) отредактирован\n9. Изменения сохранены\n10. Сумма обновилась в системе\n11. Проводки внутреннего учёта используют Amount (Payment CCY) для расчётов'
    },
    # Row 14: TC-TEST-CASES-014 - Event CCY field
    'Event CCY. Used as an information field': {
        'row': 14,
        'title': 'Verify Event CCY field as information field on Client Event Payment form',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Client Event Payment\n3. Есть событие для редактирования',
        'steps': '1. Открыть форму Client Event Payment\n2. Найти поле "Event CCY"\n3. Проверить что поле редактируемое\n4. Отредактировать Event CCY с USD на EUR\n5. Сохранить форму\n6. Открыть событие повторно\n7. Проверить что Event CCY = EUR\n8. Изменить Event CCY обратно на USD\n9. Сохранить форму\n10. Проверить что Event CCY = USD',
        'expected_results': '1. Форма Client Event Payment открыта\n2. Поле "Event CCY" найдено\n3. Поле редактируемое\n4. Event CCY изменён на EUR\n5. Форма сохранена успешно\n6. Событие открыто повторно\n7. Event CCY = EUR (изменения сохранены)\n8. Event CCY изменён на USD\n9. Форма сохранена успешно\n10. Event CCY = USD'
    },
    # Row 15: TC-TEST-CASES-015 - Rate field
    'Rate. Filled with data from Excel file': {
        'row': 15,
        'title': 'Verify Rate field filled from Excel file import',
        'preconditions': '1. Пользователь авторизован с ролью Custody\n2. Открыта форма Client Event Payment\n3. Есть Excel файл с колонками: ID, Amount (Payment CCY), Payment CCY, Rate',
        'steps': '1. Открыть форму Events (C)\n2. Нажать кнопку "Update entitlements"\n3. Выбрать Excel файл с данными конвертации\n4. В файле убедиться что есть колонка Rate со значением 58.0619\n5. Загрузить файл\n6. Проверить что импорт выполнен успешно\n7. Открыть импортированное событие\n8. Проверить что Rate = 58.0619\n9. Попробовать отредактировать Rate вручную\n10. Проверить что поле Rate не редактируемое',
        'expected_results': '1. Форма Events (C) открыта\n2. Диалог "Update entitlements" открыт\n3. Файл выбран\n4. Колонка Rate присутствует с значением 58.0619\n5. Файл загружен успешно\n6. Импорт завершён без ошибок\n7. Событие открыто\n8. Rate = 58.0619 (из файла)\n9. Поле Rate недоступно для ручного редактирования\n10. Rate = 58.0619, не редактируется'
    },
    # Row 16: TC-TEST-CASES-016 - Amount (Payment CCY) field
    'Amount (Payment CCY). This is a renamed existing Amount field': {
        'row': 16,
        'title': 'Verify Amount (Payment CCY) field - renamed Amount',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Client Event Payment\n3. Есть событие с суммой',
        'steps': '1. Открыть форму Client Event Payment\n2. Найти поле "Amount (Payment CCY)"\n3. Проверить что это переименованное поле Amount\n4. Запомнить текущее значение\n5. Отредактировать Amount (Payment CCY)\n6. Сохранить форму\n7. Открыть событие повторно\n8. Проверить что значение обновилось\n9. Проверить что проводки внутреннего учёта используют новое значение',
        'expected_results': '1. Форма Client Event Payment открыта\n2. Поле "Amount (Payment CCY)" найдено\n3. Это переименованное поле Amount (старое = Amount)\n4. Значение зафиксировано\n5. Amount (Payment CCY) отредактирован\n6. Форма сохранена успешно\n7. Событие открыто\n8. Значение обновилось на новое\n9. Проводки внутреннего учёта используют Amount (Payment CCY)'
    },
    # Row 17: TC-TEST-CASES-017 - Currency text for Per Piece, Amount, Gross Amount
    'For Per Piece, Amount (Event CCY), and Gross Amount fields': {
        'row': 17,
        'title': 'Verify currency text display for Per Piece, Amount, Gross Amount fields',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Client Event Payment\n3. Есть событие с Per Piece, Amount, Gross Amount',
        'steps': '1. Открыть форму Client Event Payment\n2. Найти поле "Per Piece"\n3. Проверить что рядом с Per Piece отображается валюта (текстом)\n4. Найти поле "Amount"\n5. Проверить что рядом с Amount отображается валюта (текстом)\n6. Найти поле "Gross Amount"\n7. Проверить что рядом с Gross Amount отображается валюта (текстом)\n8. Проверить что валюта взята из Event CCY\n9. Изменить Event CCY\n10. Сохранить форму\n11. Проверить что валюта у всех трёх полей обновилась',
        'expected_results': '1. Форма Client Event Payment открыта\n2. Поле "Per Piece" найдено\n3. Рядом с Per Piece отображается валюта (например, "USD")\n4. Поле "Amount" найдено\n5. Рядом с Amount отображается валюта\n6. Поле "Gross Amount" найдено\n7. Рядом с Gross Amount отображается валюта\n8. Валюта = Event CCY\n9. Event CCY изменён\n10. Форма сохранена\n11. Валюта у Per Piece, Amount, Gross Amount обновилась'
    },
    # Row 18: TC-TEST-CASES-018 - Independent editing
    'Manual editing of Amount (Event CCY), Amount (Payment CCY), Payment CCY, and Event CCY fields is independent': {
        'row': 18,
        'title': 'Verify independent editing of Amount/CCY fields',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. Открыта форма Client Event Payment\n3. Есть событие с полями Amount (Event CCY), Amount (Payment CCY), Event CCY, Payment CCY',
        'steps': '1. Открыть форму Client Event Payment\n2. Запомнить начальные значения всех 4 полей\n3. Отредактировать Amount (Event CCY) на новое значение\n4. Сохранить форму\n5. Открыть событие повторно\n6. Проверить что Amount (Event CCY) = новое значение\n7. Проверить что Amount (Payment CCY) = старое значение\n8. Проверить что Event CCY = старое значение\n9. Проверить что Payment CCY = старое значение\n10. Отредактировать Event CCY на новую валюту\n11. Сохранить форму\n12. Открыть событие повторно\n13. Проверить что Event CCY = новая валюта\n14. Проверить что остальные поля не изменились',
        'expected_results': '1. Форма Client Event Payment открыта\n2. Начальные значения зафиксированы\n3. Amount (Event CCY) изменён\n4. Форма сохранена\n5. Событие открыто\n6. Amount (Event CCY) = новое значение\n7. Amount (Payment CCY) = старое значение (не изменилось)\n8. Event CCY = старое значение (не изменилось)\n9. Payment CCY = старое значение (не изменилось)\n10. Event CCY изменён на новую валюту\n11. Форма сохранена\n12. Событие открыто\n13. Event CCY = новая валюта\n14. Amount (Event CCY), Amount (Payment CCY), Payment CCY не изменились'
    },
}

def expand_remaining_tcs():
    wb = load_workbook(INPUT_PATH)
    ws = wb.active
    
    updated_count = 0
    
    for tc_key, tc_data in EXPANDED_TCS.items():
        row_num = tc_data['row']
        
        # Update title
        ws.cell(row=row_num, column=2, value=tc_data['title'][:100])
        
        # Update steps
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
    expand_remaining_tcs()
