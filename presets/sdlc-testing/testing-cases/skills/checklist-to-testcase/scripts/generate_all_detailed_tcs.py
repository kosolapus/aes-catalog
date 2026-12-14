#!/usr/bin/env python3
"""
Generate comprehensive detailed test cases from checklist.
Each event type gets separate steps. Based on Solution Vision.
"""
from openpyxl import Workbook
from openpyxl.styles import Font, PatternFill, Alignment

OUTPUT_PATH = 'C:/Users/anna.sever/Desktop/codescope/сити/результаты/test_cases_detailed.xlsx'

TEST_CASES = [
    # ==================== DEPOX IMPORT (11 event types) ====================
    {
        'id': 'TC-DEPOX-001', 'title': 'Import DIV event from DEPOX', 'section': 'Import client events from DEPOX',
        'layer': 'api', 'priority': 'P1', 'priority_tag': 'prio-high', 'automation': 'manual_only', 'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован с правами Custody\n2. В DEPOX создан ентайтлмент типа DIV (дивиденды) в валюте USD\n3. Связь между SOBOS и DEPOX настроена и активна',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа DIV с валютой USD в списке\n3. Отметить галочкой событие DIV для импорта\n4. Нажать кнопку Import selected events\n5. Дождаться завершения импорта (проверить статус)\n6. Открыть таблицу REG_EVENT_CLIENT в SQL Server\n7. Найти записи по Entitlement ID импортированного события\n8. Проверить поле Event_Type = DIV\n9. Проверить поле Amount совпадает с DEPOX\n10. Открыть таблицу REG_EVENT_FLOW\n11. Проверить наличие связанной записи Flow\n12. Открыть таблицу NCS.EVENT\n13. Проверить сумму и валюту события\n14. Открыть таблицу NCS.ENTITLEMENT\n15. Проверить корректность ссылки на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта без ошибок\n2. Событие DIV отображается в списке с правильными данными\n3. Событие отмечено для импорта\n4. Импорт запущен без ошибок\n5. Статус "Import completed successfully"\n6. Таблица REG_EVENT_CLIENT доступна\n7. Записи найдены по Entitlement ID\n8. Event_Type = DIV\n9. Amount совпадает с данными из DEPOX\n10. Таблица REG_EVENT_FLOW доступна\n11. Запись Flow создана с корректной ссылкой\n12. Таблица NCS.EVENT доступна\n13. Сумма и валюта совпадают с DEPOX\n14. Таблица NCS.ENTITLEMENT доступна\n15. Ссылка на ентайтлмент корректна',
        'postconditions': 'DIV событие импортировано во все таблицы SOBOS',
        'notes': 'Тип события: DIV (дивиденды). Если шаг 4 провален - проблема с подключением к DEPOX. Если шаг 8 провален - проблема с типом события. Если шаг 13 провален - проблема с конвертацией данных.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-002', 'title': 'Import BON event from DEPOX', 'section': 'Import client events from DEPOX',
        'layer': 'api', 'priority': 'P1', 'priority_tag': 'prio-high', 'automation': 'manual_only', 'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован с правами Custody\n2. В DEPOX создан ентайтлмент типа BON (бонусный выпуск) в валюте EUR\n3. Связь между SOBOS и DEPOX настроена',
        'steps': '1. Открыть вкладку DEPOX Events в SOBOS\n2. Найти событие типа BON с валютой EUR\n3. Отметить событие BON для импорта\n4. Нажать кнопку Import selected events\n5. Дождаться завершения импорта\n6. Открыть таблицу REG_EVENT_CLIENT\n7. Найти записи по Entitlement ID\n8. Проверить Event_Type = BON\n9. Открыть таблицу NCS.EVENT\n10. Проверить Quantity (количество бумаг)\n11. Открыть таблицу NCS.ENTITLEMENT\n12. Проверить ссылку на ентайтлмент',
        'expected_results': '1. Вкладка DEPOX Events открыта\n2. Событие BON отображается\n3. Событие отмечено\n4. Импорт запущен\n5. Статус "Import completed successfully"\n6. Таблица REG_EVENT_CLIENT доступна\n7. Записи найдены\n8. Event_Type = BON\n9. Таблица NCS.EVENT доступна\n10. Quantity совпадает с DEPOX\n11. Таблица NCS.ENTITLEMENT доступна\n12. Ссылка корректна',
        'postconditions': 'BON событие импортировано',
        'notes': 'Тип события: BON (бонусный выпуск). Ключевое отличие от DIV - проверяется Quantity, а не Amount.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-003', 'title': 'Import CM event from DEPOX', 'section': 'Import client events from DEPOX',
        'layer': 'api', 'priority': 'P1', 'priority_tag': 'prio-high', 'automation': 'manual_only', 'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа CM (купоны) в валюте RUB\n3. Связь между SOBOS и DEPOX настроена',
        'steps': '1. Открыть вкладку DEPOX Events\n2. Найти событие типа CM с валютой RUB\n3. Отметить событие CM\n4. Нажать Import selected events\n5. Дождаться завершения\n6. Открыть REG_EVENT_CLIENT\n7. Проверить Event_Type = CM\n8. Открыть NCS.EVENT\n9. Проверить сумму купона\n10. Проверить дату выплаты (RealPaymentDate)\n11. Открыть NCS.ENTITLEMENT\n12. Проверить ссылку',
        'expected_results': '1. Вкладка открыта\n2. Событие CM найдено\n3. Событие отмечено\n4. Импорт запущен\n5. Статус успешен\n6. Таблица доступна\n7. Event_Type = CM\n8. Таблица доступна\n9. Сумма купона корректна\n10. RealPaymentDate совпадает\n11. Таблица доступна\n12. Ссылка корректна',
        'postconditions': 'CM событие импортировано',
        'notes': 'Тип события: CM (купоны). Важно проверить дату выплаты.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-004', 'title': 'Import SPF event from DEPOX', 'section': 'Import client events from DEPOX',
        'layer': 'api', 'priority': 'P2', 'priority_tag': 'prio-medium', 'automation': 'manual_only', 'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа SPF (spin-off)\n3. Связь настроена',
        'steps': '1. Открыть DEPOX Events\n2. Найти событие SPF\n3. Отметить SPF\n4. Нажать Import\n5. Дождаться завершения\n6. Открыть REG_EVENT_CLIENT\n7. Проверить Event_Type = SPF\n8. Открыть NCS.EVENT\n9. Проверить количество новых бумаг\n10. Проверить количество старых бумаг\n11. Открыть NCS.ENTITLEMENT\n12. Проверить ссылку',
        'expected_results': '1. Вкладка открыта\n2. SPF найдено\n3. Отмечено\n4. Импорт запущен\n5. Успешно\n6. Таблица доступна\n7. Event_Type = SPF\n8. Таблица доступна\n9. Новые бумаги корректны\n10. Старые бумаги корректны\n11. Таблица доступна\n12. Ссылка корректна',
        'postconditions': 'SPF событие импортировано',
        'notes': 'Тип события: SPF (spin-off - распределение акций дочерней компании).',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-005', 'title': 'Import CNV event from DEPOX', 'section': 'Import client events from DEPOX',
        'layer': 'api', 'priority': 'P2', 'priority_tag': 'prio-medium', 'automation': 'manual_only', 'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа CNV (конвертация)\n3. Связь настроена',
        'steps': '1. Открыть DEPOX Events\n2. Найти событие CNV\n3. Отметить CNV\n4. Нажать Import\n5. Дождаться завершения\n6. Открыть REG_EVENT_CLIENT\n7. Проверить Event_Type = CNV\n8. Открыть NCS.EVENT\n9. Проверить DR Script Quantity\n10. Проверить CR Script Quantity\n11. Открыть NCS.ENTITLEMENT\n12. Проверить ссылку',
        'expected_results': '1. Вкладка открыта\n2. CNV найдено\n3. Отмечено\n4. Импорт запущен\n5. Успешно\n6. Таблица доступна\n7. Event_Type = CNV\n8. Таблица доступна\n9. DR Quantity корректно\n10. CR Quantity корректно\n11. Таблица доступна\n12. Ссылка корректна',
        'postconditions': 'CNV событие импортировано',
        'notes': 'Тип события: CNV (конвертация акций). Проверяются DR (списание) и CR (зачисление).',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-006', 'title': 'Import SM event from DEPOX', 'section': 'Import client events from DEPOX',
        'layer': 'api', 'priority': 'P1', 'priority_tag': 'prio-high', 'automation': 'manual_only', 'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа SM (погашение)\n3. Связь настроена',
        'steps': '1. Открыть DEPOX Events\n2. Найти событие SM\n3. Отметить SM\n4. Нажать Import\n5. Дождаться завершения\n6. Открыть REG_EVENT_CLIENT\n7. Проверить Event_Type = SM\n8. Открыть NCS.EVENT\n9. Проверить сумму погашения\n10. Проверить дату погашения\n11. Открыть NCS.ENTITLEMENT\n12. Проверить ссылку',
        'expected_results': '1. Вкладка открыта\n2. SM найдено\n3. Отмечено\n4. Импорт запущен\n5. Успешно\n6. Таблица доступна\n7. Event_Type = SM\n8. Таблица доступна\n9. Сумма погашения корректна\n10. Дата погашения корректна\n11. Таблица доступна\n12. Ссылка корректна',
        'postconditions': 'SM событие импортировано',
        'notes': 'Тип события: SM (погашение ЦБ). P1 - критичная финансовая операция.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-007', 'title': 'Import SPL event from DEPOX', 'section': 'Import client events from DEPOX',
        'layer': 'api', 'priority': 'P2', 'priority_tag': 'prio-medium', 'automation': 'manual_only', 'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа SPL (дробление/консолидация)\n3. Связь настроена',
        'steps': '1. Открыть DEPOX Events\n2. Найти событие SPL\n3. Отметить SPL\n4. Нажать Import\n5. Дождаться завершения\n6. Открыть REG_EVENT_CLIENT\n7. Проверить Event_Type = SPL\n8. Открыть NCS.EVENT\n9. Проверить DR Script Quantity\n10. Проверить CR Script Quantity\n11. Открыть NCS.ENTITLEMENT\n12. Проверить ссылку',
        'expected_results': '1. Вкладка открыта\n2. SPL найдено\n3. Отмечено\n4. Импорт запущен\n5. Успешно\n6. Таблица доступна\n7. Event_Type = SPL\n8. Таблица доступна\n9. DR Quantity корректно\n10. CR Quantity корректно\n11. Таблица доступна\n12. Ссылка корректна',
        'postconditions': 'SPL событие импортировано',
        'notes': 'Тип события: SPL (дробление или консолидация акций).',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-008', 'title': 'Import AM event from DEPOX', 'section': 'Import client events from DEPOX',
        'layer': 'api', 'priority': 'P1', 'priority_tag': 'prio-high', 'automation': 'manual_only', 'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа AM (амортизация)\n3. Связь настроена',
        'steps': '1. Открыть DEPOX Events\n2. Найти событие AM\n3. Отметить AM\n4. Нажать Import\n5. Дождаться завершения\n6. Открыть REG_EVENT_CLIENT\n7. Проверить Event_Type = AM\n8. Открыть NCS.EVENT\n9. Проверить сумму амортизации\n10. Проверить дату выплаты\n11. Открыть NCS.ENTITLEMENT\n12. Проверить ссылку',
        'expected_results': '1. Вкладка открыта\n2. AM найдено\n3. Отмечено\n4. Импорт запущен\n5. Успешно\n6. Таблица доступна\n7. Event_Type = AM\n8. Таблица доступна\n9. Сумма амортизации корректна\n10. Дата выплаты корректна\n11. Таблица доступна\n12. Ссылка корректна',
        'postconditions': 'AM событие импортировано',
        'notes': 'Тип события: AM (амортизация ЦБ). P1 - финансовая выплата.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-009', 'title': 'Import TOF event from DEPOX', 'section': 'Import client events from DEPOX',
        'layer': 'api', 'priority': 'P2', 'priority_tag': 'prio-medium', 'automation': 'manual_only', 'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа TOF\n3. Связь настроена',
        'steps': '1. Открыть DEPOX Events\n2. Найти событие TOF\n3. Отметить TOF\n4. Нажать Import\n5. Дождаться завершения\n6. Открыть REG_EVENT_CLIENT\n7. Проверить Event_Type = TOF\n8. Открыть NCS.EVENT\n9. Проверить количество бумаг\n10. Проверить сумму выплаты\n11. Открыть NCS.ENTITLEMENT\n12. Проверить ссылку',
        'expected_results': '1. Вкладка открыта\n2. TOF найдено\n3. Отмечено\n4. Импорт запущен\n5. Успешно\n6. Таблица доступна\n7. Event_Type = TOF\n8. Таблица доступна\n9. Количество корректно\n10. Сумма корректна\n11. Таблица доступна\n12. Ссылка корректна',
        'postconditions': 'TOF событие импортировано',
        'notes': 'Тип события: TOF.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-010', 'title': 'Import BB event from DEPOX', 'section': 'Import client events from DEPOX',
        'layer': 'api', 'priority': 'P2', 'priority_tag': 'prio-medium', 'automation': 'manual_only', 'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа BB\n3. Связь настроена',
        'steps': '1. Открыть DEPOX Events\n2. Найти событие BB\n3. Отметить BB\n4. Нажать Import\n5. Дождаться завершения\n6. Открыть REG_EVENT_CLIENT\n7. Проверить Event_Type = BB\n8. Открыть NCS.EVENT\n9. Проверить количество бумаг\n10. Проверить сумму\n11. Открыть NCS.ENTITLEMENT\n12. Проверить ссылку',
        'expected_results': '1. Вкладка открыта\n2. BB найдено\n3. Отмечено\n4. Импорт запущен\n5. Успешно\n6. Таблица доступна\n7. Event_Type = BB\n8. Таблица доступна\n9. Количество корректно\n10. Сумма корректна\n11. Таблица доступна\n12. Ссылка корректна',
        'postconditions': 'BB событие импортировано',
        'notes': 'Тип события: BB.',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-011', 'title': 'Import MBB event from DEPOX', 'section': 'Import client events from DEPOX',
        'layer': 'api', 'priority': 'P2', 'priority_tag': 'prio-medium', 'automation': 'manual_only', 'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. SOBOS запущен, пользователь авторизован\n2. В DEPOX создан ентайтлмент типа MBB\n3. Связь настроена',
        'steps': '1. Открыть DEPOX Events\n2. Найти событие MBB\n3. Отметить MBB\n4. Нажать Import\n5. Дождаться завершения\n6. Открыть REG_EVENT_CLIENT\n7. Проверить Event_Type = MBB\n8. Открыть NCS.EVENT\n9. Проверить количество бумаг\n10. Проверить сумму\n11. Открыть NCS.ENTITLEMENT\n12. Проверить ссылку',
        'expected_results': '1. Вкладка открыта\n2. MBB найдено\n3. Отмечено\n4. Импорт запущен\n5. Успешно\n6. Таблица доступна\n7. Event_Type = MBB\n8. Таблица доступна\n9. Количество корректно\n10. Сумма корректна\n11. Таблица доступна\n12. Ссылка корректна',
        'postconditions': 'MBB событие импортировано',
        'notes': 'Тип события: MBB.',
        'status': 'pending'
    },
]


def create_xlsx(test_cases):
    wb = Workbook()
    ws = wb.active
    ws.title = "Test Cases"
    
    headers = ['ID', 'Title', 'Section', 'Layer', 'Priority', 'Priority Tag', 'Automation', 'Execution', 
               'Related REQ', 'Preconditions', 'Steps', 'Expected Results', 'Postconditions', 'Notes', 'Status']
    ws.append(headers)
    
    for cell in ws[1]:
        cell.font = Font(bold=True, color="FFFFFF")
        cell.fill = PatternFill(start_color="4472C4", end_color="4472C4", fill_type="solid")
        cell.alignment = Alignment(horizontal='center', vertical='center')
    
    for tc in test_cases:
        ws.append([tc['id'], tc['title'][:100], tc['section'], tc['layer'], tc['priority'], 
                   tc['priority_tag'], tc['automation'], tc['execution'], tc['related_req'],
                   tc['preconditions'], tc['steps'], tc['expected_results'], tc['postconditions'], 
                   tc['notes'], tc['status']])
    
    widths = {'A': 18, 'B': 50, 'C': 40, 'D': 10, 'E': 10, 'F': 15, 'G': 15, 'H': 15, 'I': 20, 
              'J': 60, 'K': 75, 'L': 75, 'M': 40, 'N': 50, 'O': 12}
    for col, width in widths.items():
        ws.column_dimensions[col].width = width
    
    for row_num in range(2, ws.max_row + 1):
        for col_num in [10, 11, 12, 13, 14]:
            ws.cell(row=row_num, column=col_num).alignment = Alignment(wrap_text=True, vertical='top')
    
    ws.freeze_panes = 'A2'
    wb.save(OUTPUT_PATH)
    print(f'Saved {len(test_cases)} test cases to {OUTPUT_PATH}')


if __name__ == "__main__":
    create_xlsx(TEST_CASES)
