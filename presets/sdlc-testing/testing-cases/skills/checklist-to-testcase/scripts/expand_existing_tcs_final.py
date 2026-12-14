#!/usr/bin/env python3
"""
Expand test cases in existing Excel file with detailed semantic steps.
Based on Solution Vision requirements.
"""
from openpyxl import load_workbook
from openpyxl.styles import Alignment

INPUT_PATH = 'C:/Users/anna.sever/Desktop/codescope/сити/результаты/test_cases_from_checklist.xlsx'
OUTPUT_PATH = 'C:/Users/anna.sever/Desktop/codescope/сити/результаты/test_cases_from_checklist.xlsx'

# Detailed steps mapped by title keywords
EXPANDED_TCS = {
    'Check import of all event types (DIV, BON, CM, SPF, CNV, SM, SPL, AM, TOF, BB, MBB) from DEPOX': {
        'title': 'Import all event types from DEPOX (DIV, BON, CM, SPF, CNV, SM, SPL, AM, TOF, BB, MBB)',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Проверить подключение к DEPOX (статус соединения = Connected)\n3. Найти событие типа DIV (дивиденды) в списке импорта\n4. Нажать кнопку Import для события DIV\n5. Проверить статус импорта DIV события = Imported\n6. Найти событие типа BON (бонусный выпуск) в списке\n7. Нажать кнопку Import для события BON\n8. Проверить статус импорта BON события = Imported\n9. Найти событие типа CM (купоны) в списке\n10. Нажать кнопку Import для события CM\n11. Проверить статус импорта CM события = Imported\n12. Найти событие типа SPF (spin-off) в списке\n13. Нажать кнопку Import для события SPF\n14. Проверить статус импорта SPF события = Imported\n15. Найти событие типа CNV (конвертация) в списке\n16. Нажать кнопку Import для события CNV\n17. Проверить статус импорта CNV события = Imported\n18. Найти событие типа SM (погашение) в списке\n19. Нажать кнопку Import для события SM\n20. Проверить статус импорта SM события = Imported\n21. Найти событие типа SPL (дробление) в списке\n22. Нажать кнопку Import для события SPL\n23. Проверить статус импорта SPL события = Imported\n24. Найти событие типа AM (амортизация) в списке\n25. Нажать кнопку Import для события AM\n26. Проверить статус импорта AM события = Imported\n27. Найти событие типа TOF в списке\n28. Нажать кнопку Import для события TOF\n29. Проверить статус импорта TOF события = Imported\n30. Найти событие типа BB в списке\n31. Нажать кнопку Import для события BB\n32. Проверить статус импорта BB события = Imported\n33. Найти событие типа MBB в списке\n34. Нажать кнопку Import для события MBB\n35. Проверить статус импорта MBB события = Imported',
        'expected_results': '1. Вкладка DEPOX Events открыта без ошибок\n2. Подключение к DEPOX активно, статус "Connected"\n3. Событие DIV отображается с корректными данными (сумма, валюта, дата)\n4. Импорт DIV события запущен\n5. DIV событие импортировано успешно, статус "Imported"\n6. Событие BON отображается с корректными данными (количество бумаг)\n7. Импорт BON события запущен\n8. BON событие импортировано успешно\n9. Событие CM отображается с корректными данными (сумма купона, дата)\n10. Импорт CM события запущен\n11. CM событие импортировано успешно\n12. Событие SPF отображается с корректными данными\n13. Импорт SPF события запущен\n14. SPF событие импортировано успешно\n15. Событие CNV отображается с корректными данными (DR/CR quantity)\n16. Импорт CNV события запущен\n17. CNV событие импортировано успешно\n18. Событие SM отображается с корректными данными (сумма погашения)\n19. Импорт SM события запущен\n20. SM событие импортировано успешно\n21. Событие SPL отображается с корректными данными\n22. Импорт SPL события запущен\n23. SPL событие импортировано успешно\n24. Событие AM отображается с корректными данными (сумма амортизации)\n25. Импорт AM события запущен\n26. AM событие импортировано успешно\n27. Событие TOF отображается с корректными данными\n28. Импорт TOF события запущен\n29. TOF событие импортировано успешно\n30. Событие BB отображается с корректными данными\n31. Импорт BB события запущен\n32. BB событие импортировано успешно\n33. Событие MBB отображается с корректными данными\n34. Импорт MBB события запущен\n35. MBB событие импортировано успешно, все 11 событий в статусе "Imported"'
    },
    'Check filling of new fields in imported client events': {
        'title': 'Verify new fields (Amount Event CCY, Amount Payment CCY, Event CCY, Payment CCY) in imported events',
        'steps': '1. Открыть форму Event (C) -> Payment\n2. Найти импортированное из DEPOX событие\n3. Открыть событие для просмотра деталей\n4. Проверить поле Amount (Event CCY)\n5. Проверить поле Event CCY\n6. Проверить поле Amount (Payment CCY)\n7. Проверить поле Payment CCY\n8. Сравнить Amount (Event CCY) с Amount (Payment CCY)\n9. Сравнить Event CCY с Payment CCY\n10. Отредактировать поле Amount (Event CCY)\n11. Проверить что другие поля не изменились\n12. Отредактировать поле Event CCY\n13. Проверить что другие поля не изменились\n14. Отредактировать поле Amount (Payment CCY)\n15. Проверить что другие поля не изменились\n16. Отредактировать поле Payment CCY\n17. Проверить что другие поля не изменились',
        'expected_results': '1. Форма Event (C) -> Payment открыта\n2. Импортированное событие найдено в списке\n3. Детали события открыты\n4. Поле Amount (Event CCY) заполнено значением из DEPOX\n5. Поле Event CCY заполнено валютой из DEPOX\n6. Поле Amount (Payment CCY) заполнено значением из DEPOX\n7. Поле Payment CCY заполнено валютой из DEPOX\n8. Amount (Event CCY) = Amount (Payment CCY) (по умолчанию)\n9. Event CCY = Payment CCY (по умолчанию)\n10. Amount (Event CCY) отредактирован успешно\n11. Поля Event CCY, Amount (Payment CCY), Payment CCY не изменились\n12. Event CCY отредактирован успешно\n13. Поля Amount (Event CCY), Amount (Payment CCY), Payment CCY не изменились\n14. Amount (Payment CCY) отредактирован успешно\n15. Поля Amount (Event CCY), Event CCY, Payment CCY не изменились\n16. Payment CCY отредактирован успешно\n17. Поля Amount (Event CCY), Event CCY, Amount (Payment CCY) не изменились'
    },
    'Check re-import after changes in "Cash Net" and "PriceCcy" columns in DEPOX': {
        'title': 'Re-import after changes in DEPOX - verify history tracking',
        'steps': '1. Запомнить текущие значения события в SOBOS\n2. Открыть таблицу NCS.EVENT_HIST\n3. Проверить что история пуста для этого события\n4. Изменить значение Cash Net в DEPOX\n5. Изменить значение PriceCcy в DEPOX\n6. Сохранить изменения в DEPOX\n7. В SOBOS открыть вкладку DEPOX Events\n8. Найти изменённое событие\n9. Нажать кнопку Re-import\n10. Дождаться завершения импорта\n11. Открыть таблицу NCS.EVENT_HIST\n12. Проверить наличие старой записи в истории\n13. Проверить что старая запись содержит исходные значения\n14. Открыть таблицу NCS.ENTITLEMENT_HIST\n15. Проверить наличие старой записи в истории\n16. Открыть актуальное событие в SOBOS\n17. Проверить что Amount (Event CCY) обновлён\n18. Проверить что Amount (Payment CCY) обновлён\n19. Проверить что Event CCY обновлён\n20. Проверить что Payment CCY обновлён',
        'expected_results': '1. Текущие значения зафиксированы\n2. Таблица NCS.EVENT_HIST доступна\n3. История пуста для этого Entitlement ID\n4. Cash Net изменён в DEPOX\n5. PriceCcy изменён в DEPOX\n6. Изменения сохранены в DEPOX\n7. Вкладка DEPOX Events открыта\n8. Изменённое событие найдено (обновлено в DEPOX)\n9. Re-import запущен\n10. Импорт завершён успешно\n11. Таблица NCS.EVENT_HIST содержит новую запись\n12. Старая запись в истории найдена\n13. Старая запись содержит исходные значения (до изменения)\n14. Таблица NCS.ENTITLEMENT_HIST содержит новую запись\n15. Старая запись в истории найдена\n16. Актуальное событие открыто\n17. Amount (Event CCY) = новое значение из DEPOX\n18. Amount (Payment CCY) = новое значение из DEPOX\n19. Event CCY = новая валюта из DEPOX\n20. Payment CCY = новая валюта из DEPOX'
    },
    'Check changes in upper grid (Event': {
        'title': 'Verify Update entitlements button added to Events(C) form',
        'steps': '1. Войти в систему под ролью Custody\n2. Открыть меню Events\n3. Выбрать подменю (C) - Client Events\n4. Проверить наличие кнопки Update entitlements в верхней сетке\n5. Нажать на кнопку Update entitlements\n6. Проверить открытие диалога выбора файла\n7. Нажать Отмена в диалоге\n8. Проверить что форма осталась открытой',
        'expected_results': '1. Пользователь авторизован с ролью Custody\n2. Меню Events открыто\n3. Форма Client Events (C) открыта\n4. Кнопка Update entitlements видна в верхней сетке, активна\n5. Диалог выбора файла Excel открыт\n6. Диалог "Open file" отображается с фильтром .xlsx\n7. Диалог закрыт\n8. Форма Events (C) осталась открытой, данные не изменены'
    },
    '"Price Currency" column has been renamed "Event CCY".': {
        'title': 'Verify Price Currency field renamed to Event CCY',
        'steps': '1. Открыть форму Events (C)\n2. Посмотреть на заголовки колонок в верхнем гриде\n3. Найти поле, которое раньше называлось Price Currency\n4. Проверить новое название поля\n5. Открыть событие для редактирования\n6. Проверить название поля в форме',
        'expected_results': '1. Форма Events (C) открыта\n2. Заголовки колонок отображаются\n3. Поле найдено в верхнем гриде\n4. Название изменено с "Price Currency" на "Event CCY"\n5. Форма редактирования события открыта\n6. В форме поле также называется "Event CCY"'
    },
    'Check changes in bottom grid (Event': {
        'title': 'Verify new columns in bottom grid',
        'steps': '1. Открыть форму Events (C)\n2. Прокрутить до нижнего грида\n3. Найти колонку Amount (Event CCY)\n4. Найти колонку Event CCY\n5. Найти колонку Rate\n6. Найти колонку Amount (Payment CCY)\n7. Открыть событие с данными\n8. Проверить все новые колонки отображаются',
        'expected_results': '1. Форма Events (C) открыта\n2. Нижний грид виден\n3. Колонка Amount (Event CCY) добавлена\n4. Колонка Event CCY добавлена\n5. Колонка Rate добавлена\n6. Колонка Amount (Payment CCY) добавлена\n7. Событие с данными открыто\n8. Все 4 новые колонки отображаются с корректными значениями'
    },
    'Displaying new and old records in the grid is correctly.': {
        'title': 'Verify display of new and old records in grid',
        'steps': '1. Открыть форму Events (C)\n2. Найти старые записи (до обновления)\n3. Проверить отображение старых записей\n4. Найти новые записи (после обновления)\n5. Проверить отображение новых записей\n6. Проверить что все новые колонки заполнены в новых записях',
        'expected_results': '1. Форма Events (C) открыта\n2. Старые записи найдены\n3. Старые записи отображаются корректно (старые поля)\n4. Новые записи найдены\n5. Новые записи отображаются с новыми колонками\n6. Все новые колонки (Amount Event CCY, Event CCY, Rate, Amount Payment CCY) заполнены в новых записях'
    },
    'Check changes in "Client Event Payment" form': {
        'title': 'Verify new fields on Client Event Payment form',
        'steps': '1. Открыть форму Client Event Payment\n2. Проверить наличие поля Amount (Event CCY)\n3. Проверить наличие поля Event CCY\n4. Проверить наличие поля Rate\n5. Проверить наличие поля Amount (Payment CCY)\n6. Отредактировать каждое поле\n7. Сохранить форму',
        'expected_results': '1. Форма Client Event Payment открыта\n2. Поле Amount (Event CCY) присутствует\n3. Поле Event CCY присутствует\n4. Поле Rate присутствует\n5. Поле Amount (Payment CCY) присутствует\n6. Все поля редактируются\n7. Форма сохранена успешно'
    },
}

def expand_test_cases():
    wb = load_workbook(INPUT_PATH)
    ws = wb.active
    
    # Find column indices
    col_id = None
    col_title = None
    col_steps = None
    col_expected = None
    
    for col_idx, cell in enumerate(ws[1], 1):
        if cell.value == 'ID':
            col_id = col_idx
        elif cell.value == 'Title':
            col_title = col_idx
        elif cell.value == 'Steps':
            col_steps = col_idx
        elif cell.value == 'Expected Results':
            col_expected = col_idx
    
    print(f'Columns: ID={col_id}, Title={col_title}, Steps={col_steps}, Expected={col_expected}')
    
    updated_count = 0
    
    # Update test cases by matching title keywords
    for row_num in range(2, ws.max_row + 1):
        title_cell = ws.cell(row=row_num, column=col_title)
        title = title_cell.value
        
        if not title:
            continue
        
        # Find matching expanded TC
        for keyword, tc_data in EXPANDED_TCS.items():
            if keyword.lower() in title.lower() or title.lower() in keyword.lower():
                # Update title
                if col_title:
                    ws.cell(row=row_num, column=col_title, value=tc_data['title'][:100])
                
                # Update steps
                if col_steps:
                    ws.cell(row=row_num, column=col_steps, value=tc_data['steps'])
                
                # Update expected results
                if col_expected:
                    ws.cell(row=row_num, column=col_expected, value=tc_data['expected_results'])
                
                # Set wrap text
                for col_num in [col_steps, col_expected]:
                    if col_num:
                        cell = ws.cell(row=row_num, column=col_num)
                        cell.alignment = Alignment(wrap_text=True, vertical='top')
                
                updated_count += 1
                print(f'Updated row {row_num}: {tc_data["title"][:50]}...')
                break
    
    wb.save(OUTPUT_PATH)
    print(f'\nUpdated {updated_count} test cases')

if __name__ == "__main__":
    expand_test_cases()
