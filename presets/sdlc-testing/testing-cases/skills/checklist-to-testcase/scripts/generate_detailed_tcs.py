#!/usr/bin/env python3
"""
Generate detailed test cases from checklist with proper step breakdown.
Each event type (DIV, BON, CM, etc.) gets its own step.
Based on Solution Vision requirements.
"""
from openpyxl import Workbook
from openpyxl.styles import Font, PatternFill, Alignment

OUTPUT_PATH = 'C:/Users/anna.sever/Desktop/codescope/сити/результаты/test_cases_detailed.xlsx'

# Detailed test cases with semantic step breakdown
TEST_CASES = [
    # ==================== DEPOX IMPORT ====================
    {
        'id': 'TC-DEPOX-001',
        'title': 'Import DIV event from DEPOX',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P1',
        'priority_tag': 'prio-high',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован с правами Custody\n2. В DEPOX создан ентайтлмент типа DIV (дивиденды) в валюте USD\n3. Связь между SOBOS и DEPOX настроена и активна',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа DIV с валютой USD\n3. Нажать кнопку Import selected events\n4. Дождаться завершения импорта\n5. Открыть таблицу REG_EVENT_CLIENT (SQL Server)\n6. Проверить наличие записи с Event_Type = DIV\n7. Открыть таблицу REG_EVENT_FLOW\n8. Проверить наличие связанной записи Flow\n9. Открыть таблицу NCS.EVENT\n10. Проверить сумму и валюту события\n11. Открыть таблицу NCS.ENTITLEMENT\n12. Проверить ссылку на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта\n2. Событие DIV отображается в списке\n3. Импорт запущен без ошибок\n4. Сообщение "Import completed successfully"\n5. Таблица REG_EVENT_CLIENT доступна\n6. Запись создана с правильными данными (Event_Type=DIV, Amount, Currency=USD)\n7. Таблица REG_EVENT_FLOW доступна\n8. Запись Flow создана с корректной ссылкой на событие\n9. Таблица NCS.EVENT доступна\n10. Сумма и валюта совпадают с данными из DEPOX\n11. Таблица NCS.ENTITLEMENT доступна\n12. Ссылка на ентайтлмент корректна',
        'postconditions': 'DIV событие импортировано во все таблицы SOBOS',
        'notes': 'Тип события: DIV (дивиденды). Если шаг 3 провален - импорт не выполнен. Если шаг 6 провален - проблема с REG_EVENT_CLIENT. Если шаг 10 провален - проблема с конвертацией данных.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-002',
        'title': 'Import BON event from DEPOX',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P1',
        'priority_tag': 'prio-high',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован с правами Custody\n2. В DEPOX создан ентайтлмент типа BON (бонусный выпуск) в валюте EUR\n3. Связь между SOBOS и DEPOX настроена и активна',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа BON с валютой EUR\n3. Нажать кнопку Import selected events\n4. Дождаться завершения импорта\n5. Открыть таблицу REG_EVENT_CLIENT (SQL Server)\n6. Проверить наличие записи с Event_Type = BON\n7. Открыть таблицу NCS.EVENT\n8. Проверить количество ценных бумаг (Quantity)\n9. Открыть таблицу NCS.ENTITLEMENT\n10. Проверить ссылку на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта\n2. Событие BON отображается в списке\n3. Импорт запущен без ошибок\n4. Сообщение "Import completed successfully"\n5. Таблица REG_EVENT_CLIENT доступна\n6. Запись создана с правильными данными (Event_Type=BON, Quantity)\n7. Таблица NCS.EVENT доступна\n8. Количество бумаг совпадает с DEPOX\n9. Таблица NCS.ENTITLEMENT доступна\n10. Ссылка на ентайтлмент корректна',
        'postconditions': 'BON событие импортировано во все таблицы SOBOS',
        'notes': 'Тип события: BON (бонусный выпуск). Ключевое отличие от DIV - проверяется Quantity, а не Amount.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-003',
        'title': 'Import CM event from DEPOX',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P1',
        'priority_tag': 'prio-high',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован с правами Custody\n2. В DEPOX создан ентайтлмент типа CM (купоны) в валюте RUB\n3. Связь между SOBOS и DEPOX настроена и активна',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа CM с валютой RUB\n3. Нажать кнопку Import selected events\n4. Дождаться завершения импорта\n5. Открыть таблицу REG_EVENT_CLIENT\n6. Проверить наличие записи с Event_Type = CM\n7. Открыть таблицу NCS.EVENT\n8. Проверить сумму купона и дату выплаты\n9. Открыть таблицу NCS.ENTITLEMENT\n10. Проверить ссылку на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта\n2. Событие CM отображается в списке\n3. Импорт запущен без ошибок\n4. Сообщение "Import completed successfully"\n5. Таблица REG_EVENT_CLIENT доступна\n6. Запись создана с правильными данными (Event_Type=CM)\n7. Таблица NCS.EVENT доступна\n8. Сумма купона и дата выплаты совпадают с DEPOX\n9. Таблица NCS.ENTITLEMENT доступна\n10. Ссылка на ентайтлмент корректна',
        'postconditions': 'CM событие импортировано во все таблицы SOBOS',
        'notes': 'Тип события: CM (купоны). Важно проверить дату выплаты (RealPaymentDate).',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-004',
        'title': 'Import SPF event from DEPOX',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа SPF (spin-off)\n3. Связь между SOBOS и DEPOX настроена',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа SPF\n3. Нажать кнопку Import selected events\n4. Дождаться завершения импорта\n5. Открыть таблицу REG_EVENT_CLIENT\n6. Проверить наличие записи с Event_Type = SPF\n7. Открыть таблицу NCS.EVENT\n8. Проверить количество новых и старых бумаг\n9. Открыть таблицу NCS.ENTITLEMENT\n10. Проверить ссылку на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта\n2. Событие SPF отображается в списке\n3. Импорт запущен без ошибок\n4. Сообщение "Import completed successfully"\n5. Таблица REG_EVENT_CLIENT доступна\n6. Запись создана с Event_Type=SPF\n7. Таблица NCS.EVENT доступна\n8. Количество новых и старых бумаг корректно\n9. Таблица NCS.ENTITLEMENT доступна\n10. Ссылка на ентайтлмент корректна',
        'postconditions': 'SPF событие импортировано',
        'notes': 'Тип события: SPF (spin-off - распределение акций дочерней компании).',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-005',
        'title': 'Import CNV event from DEPOX',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа CNV (конвертация акций)\n3. Связь между SOBOS и DEPOX настроена',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа CNV\n3. Нажать кнопку Import selected events\n4. Дождаться завершения импорта\n5. Открыть таблицу REG_EVENT_CLIENT\n6. Проверить наличие записи с Event_Type = CNV\n7. Открыть таблицу NCS.EVENT\n8. Проверить DR Script Quantity и CR Script Quantity\n9. Открыть таблицу NCS.ENTITLEMENT\n10. Проверить ссылку на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта\n2. Событие CNV отображается в списке\n3. Импорт запущен без ошибок\n4. Сообщение "Import completed successfully"\n5. Таблица REG_EVENT_CLIENT доступна\n6. Запись создана с Event_Type=CNV\n7. Таблица NCS.EVENT доступна\n8. DR и CR Quantity корректны\n9. Таблица NCS.ENTITLEMENT доступна\n10. Ссылка на ентайтлмент корректна',
        'postconditions': 'CNV событие импортировано',
        'notes': 'Тип события: CNV (конвертация акций). Проверяются оба количества - DR (списание) и CR (зачисление).',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-006',
        'title': 'Import SM event from DEPOX',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P1',
        'priority_tag': 'prio-high',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа SM (погашение ЦБ)\n3. Связь между SOBOS и DEPOX настроена',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа SM\n3. Нажать кнопку Import selected events\n4. Дождаться завершения импорта\n5. Открыть таблицу REG_EVENT_CLIENT\n6. Проверить наличие записи с Event_Type = SM\n7. Открыть таблицу NCS.EVENT\n8. Проверить сумму погашения\n9. Открыть таблицу NCS.ENTITLEMENT\n10. Проверить ссылку на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта\n2. Событие SM отображается в списке\n3. Импорт запущен без ошибок\n4. Сообщение "Import completed successfully"\n5. Таблица REG_EVENT_CLIENT доступна\n6. Запись создана с Event_Type=SM\n7. Таблица NCS.EVENT доступна\n8. Сумма погашения корректна\n9. Таблица NCS.ENTITLEMENT доступна\n10. Ссылка на ентайтлмент корректна',
        'postconditions': 'SM событие импортировано',
        'notes': 'Тип события: SM (погашение ценных бумаг). P1 приоритет - критичная финансовая операция.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-007',
        'title': 'Import SPL event from DEPOX',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа SPL (дробление/консолидация акций)\n3. Связь между SOBOS и DEPOX настроена',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа SPL\n3. Нажать кнопку Import selected events\n4. Дождаться завершения импорта\n5. Открыть таблицу REG_EVENT_CLIENT\n6. Проверить наличие записи с Event_Type = SPL\n7. Открыть таблицу NCS.EVENT\n8. Проверить DR и CR Script Quantity\n9. Открыть таблицу NCS.ENTITLEMENT\n10. Проверить ссылку на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта\n2. Событие SPL отображается в списке\n3. Импорт запущен без ошибок\n4. Сообщение "Import completed successfully"\n5. Таблица REG_EVENT_CLIENT доступна\n6. Запись создана с Event_Type=SPL\n7. Таблица NCS.EVENT доступна\n8. DR и CR Quantity корректны\n9. Таблица NCS.ENTITLEMENT доступна\n10. Ссылка на ентайтлмент корректна',
        'postconditions': 'SPL событие импортировано',
        'notes': 'Тип события: SPL (дробление или консолидация акций).',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-008',
        'title': 'Import AM event from DEPOX',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P1',
        'priority_tag': 'prio-high',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа AM (амортизация ЦБ)\n3. Связь между SOBOS и DEPOX настроена',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа AM\n3. Нажать кнопку Import selected events\n4. Дождаться завершения импорта\n5. Открыть таблицу REG_EVENT_CLIENT\n6. Проверить наличие записи с Event_Type = AM\n7. Открыть таблицу NCS.EVENT\n8. Проверить сумму амортизации\n9. Открыть таблицу NCS.ENTITLEMENT\n10. Проверить ссылку на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта\n2. Событие AM отображается в списке\n3. Импорт запущен без ошибок\n4. Сообщение "Import completed successfully"\n5. Таблица REG_EVENT_CLIENT доступна\n6. Запись создана с Event_Type=AM\n7. Таблица NCS.EVENT доступна\n8. Сумма амортизации корректна\n9. Таблица NCS.ENTITLEMENT доступна\n10. Ссылка на ентайтлмент корректна',
        'postconditions': 'AM событие импортировано',
        'notes': 'Тип события: AM (амортизация ценных бумаг). P1 приоритет - финансовая выплата.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-009',
        'title': 'Import TOF event from DEPOX',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа TOF\n3. Связь между SOBOS и DEPOX настроена',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа TOF\n3. Нажать кнопку Import selected events\n4. Дождаться завершения импорта\n5. Открыть таблицу REG_EVENT_CLIENT\n6. Проверить наличие записи с Event_Type = TOF\n7. Открыть таблицу NCS.EVENT\n8. Проверить количество бумаг и сумму выплаты\n9. Открыть таблицу NCS.ENTITLEMENT\n10. Проверить ссылку на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта\n2. Событие TOF отображается в списке\n3. Импорт запущен без ошибок\n4. Сообщение "Import completed successfully"\n5. Таблица REG_EVENT_CLIENT доступна\n6. Запись создана с Event_Type=TOF\n7. Таблица NCS.EVENT доступна\n8. Количество бумаг и сумма корректны\n9. Таблица NCS.ENTITLEMENT доступна\n10. Ссылка на ентайтлмент корректна',
        'postconditions': 'TOF событие импортировано',
        'notes': 'Тип события: TOF.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-010',
        'title': 'Import BB event from DEPOX',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа BB\n3. Связь между SOBOS и DEPOX настроена',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа BB\n3. Нажать кнопку Import selected events\n4. Дождаться завершения импорта\n5. Открыть таблицу REG_EVENT_CLIENT\n6. Проверить наличие записи с Event_Type = BB\n7. Открыть таблицу NCS.EVENT\n8. Проверить количество бумаг и сумму\n9. Открыть таблицу NCS.ENTITLEMENT\n10. Проверить ссылку на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта\n2. Событие BB отображается в списке\n3. Импорт запущен без ошибок\n4. Сообщение "Import completed successfully"\n5. Таблица REG_EVENT_CLIENT доступна\n6. Запись создана с Event_Type=BB\n7. Таблица NCS.EVENT доступна\n8. Количество и сумма корректны\n9. Таблица NCS.ENTITLEMENT доступна\n10. Ссылка на ентайтлмент корректна',
        'postconditions': 'BB событие импортировано',
        'notes': 'Тип события: BB.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-011',
        'title': 'Import MBB event from DEPOX',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа MBB\n3. Связь между SOBOS и DEPOX настроена',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа MBB\n3. Нажать кнопку Import selected events\n4. Дождаться завершения импорта\n5. Открыть таблицу REG_EVENT_CLIENT\n6. Проверить наличие записи с Event_Type = MBB\n7. Открыть таблицу NCS.EVENT\n8. Проверить количество бумаг и сумму\n9. Открыть таблицу NCS.ENTITLEMENT\n10. Проверить ссылку на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта\n2. Событие MBB отображается в списке\n3. Импорт запущен без ошибок\n4. Сообщение "Import completed successfully"\n5. Таблица REG_EVENT_CLIENT доступна\n6. Запись создана с Event_Type=MBB\n7. Таблица NCS.EVENT доступна\n8. Количество и сумма корректны\n9. Таблица NCS.ENTITLEMENT доступна\n10. Ссылка на ентайтлмент корректна',
        'postconditions': 'MBB событие импортировано',
        'notes': 'Тип события: MBB.',
        'status': 'pending'
    },
]


def create_xlsx(test_cases: list[dict]):
    """Create Excel file with test cases."""
    wb = Workbook()
    ws = wb.active
    ws.title = "Test Cases"
    
    headers = [
        'ID', 'Title', 'Section', 'Layer', 'Priority', 'Priority Tag',
        'Automation', 'Execution', 'Related REQ', 'Preconditions', 
        'Steps', 'Expected Results', 'Postconditions', 'Notes', 'Status'
    ]
    
    ws.append(headers)
    
    # Style headers
    for cell in ws[1]:
        cell.font = Font(bold=True, color="FFFFFF")
        cell.fill = PatternFill(start_color="4472C4", end_color="4472C4", fill_type="solid")
        cell.alignment = Alignment(horizontal='center', vertical='center')
    
    for tc in test_cases:
        row = [
            tc['id'],
            tc['title'][:100],
            tc['section'],
            tc['layer'],
            tc['priority'],
            tc['priority_tag'],
            tc['automation'],
            tc['execution'],
            tc['related_req'],
            tc['preconditions'],
            tc['steps'],
            tc['expected_results'],
            tc['postconditions'],
            tc['notes'],
            tc['status']
        ]
        ws.append(row)
    
    # Set column widths
    widths = {'A': 18, 'B': 50, 'C': 40, 'D': 10, 'E': 10, 'F': 15,
              'G': 15, 'H': 15, 'I': 20, 'J': 60, 'K': 70, 'L': 70,
              'M': 40, 'N': 50, 'O': 12}
    
    for col, width in widths.items():
        ws.column_dimensions[col].width = width
    
    # Wrap text for content columns
    wrap_cols = [10, 11, 12, 13, 14]
    for row_num in range(2, ws.max_row + 1):
        for col_num in wrap_cols:
            cell = ws.cell(row=row_num, column=col_num)
            cell.alignment = Alignment(wrap_text=True, vertical='top')
    
    ws.freeze_panes = 'A2'
    wb.save(OUTPUT_PATH)


if __name__ == "__main__":
    create_xlsx(TEST_CASES)
    print(f'Created {len(TEST_CASES)} test cases')
