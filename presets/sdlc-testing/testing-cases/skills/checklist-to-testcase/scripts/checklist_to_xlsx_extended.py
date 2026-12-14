#!/usr/bin/env python3
"""
Extended conversion of checklist to Excel test cases with full TC structure.
Based on checklist-to-testcase skill rules.
"""
import sys
from pathlib import Path
from openpyxl import Workbook
from openpyxl.styles import Font, PatternFill, Alignment


# Detailed test case definitions based on checklist analysis
TEST_CASES = [
    # Import client events from DEPOX
    {
        'id': 'TC-DEPOX-001',
        'title': 'Import all event types from DEPOX - positive',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P1',
        'priority_tag': 'prio-high',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-01,REQ-14',
        'preconditions': '1. Пользователь авторизован в SOBOS\n2. DEPOX содержит события типов: DIV, BON, CM, SPF, CNV, SM, SPL, AM, TOF, BB, MBB\n3. Связь с DEPOX настроена',
        'steps': '1. Выполнить импорт событий из DEPOX\n2. Проверить таблицу REG_EVENT_CLIENT\n3. Проверить таблицу REG_EVENT_FLOW\n4. Проверить таблицу REG_EVENT_CLIENT_PEND\n5. Проверить таблицу REG_EVENT_FLOW_PEND\n6. Проверить таблицу EVENT в схеме NCS\n7. Проверить таблицу ENTITLEMENT в схеме NCS',
        'expected_results': '1. Импорт выполнен без ошибок\n2. Записи добавлены в REG_EVENT_CLIENT корректно\n3. Записи добавлены в REG_EVENT_FLOW корректно\n4. Записи добавлены в REG_EVENT_CLIENT_PEND корректно\n5. Записи добавлены в REG_EVENT_FLOW_PEND корректно\n6. Записи добавлены в NCS.EVENT корректно\n7. Записи добавлены в NCS.ENTITLEMENT корректно',
        'postconditions': 'События импортированы в систему',
        'notes': 'Проверка всех типов событий: DIV, BON, CM, SPF, CNV, SM, SPL, AM, TOF, BB, MBB',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-002',
        'title': 'Verify new fields in imported client events',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P1',
        'priority_tag': 'prio-high',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-09,REQ-10,REQ-11,REQ-12,REQ-13,REQ-14',
        'preconditions': '1. Пользователь авторизован\n2. События импортированы из DEPOX',
        'steps': '1. Открыть импортированное событие\n2. Проверить поле Amount (Event CCY)\n3. Проверить поле Amount (Payment CCY)\n4. Проверить поле Event CCY\n5. Проверить поле Payment CCY',
        'expected_results': '1. Событие открыто\n2. Amount (Event CCY) заполнен значением из DEPOX\n3. Amount (Payment CCY) заполнен значением из DEPOX\n4. Event CCY заполнен валютой из DEPOX\n5. Payment CCY заполнен валютой из DEPOX\n6. Все четыре поля содержат одинаковые значения',
        'postconditions': 'Данные проверены',
        'notes': 'Поля должны быть заполнены одинаковыми значениями из DEPOX',
        'status': 'pending'
    },
    {
        'id': 'TC-DEPOX-003',
        'title': 'Re-import after changes in DEPOX - history tracking',
        'section': 'Import client events from DEPOX',
        'layer': 'api',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'api-only',
        'related_req': 'REQ-14',
        'preconditions': '1. Событие импортировано из DEPOX\n2. В DEPOX изменены значения Cash Net и PriceCcy',
        'steps': '1. Выполнить повторный импорт из DEPOX\n2. Проверить таблицу EVENT_HIST в схеме NCS\n3. Проверить таблицу ENTITLEMENT_HIST в схеме NCS\n4. Проверить значения новых полей',
        'expected_results': '1. Повторный импорт выполнен успешно\n2. Старые данные записаны в NCS.EVENT_HIST\n3. Старые данные записаны в NCS.ENTITLEMENT_HIST\n4. Amount (Event CCY) обновлен значением из DEPOX\n5. Amount (Payment CCY) обновлен значением из DEPOX\n6. Event CCY обновлен валютой из DEPOX\n7. Payment CCY обновлен валютой из DEPOX',
        'postconditions': 'История изменений сохранена',
        'notes': 'Проверка механизма истории изменений',
        'status': 'pending'
    },
    
    # Events (C) form changes
    {
        'id': 'TC-EVENTS-004',
        'title': 'Verify Update entitlements button added to Events(C) form',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P1',
        'priority_tag': 'prio-high',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-16',
        'preconditions': '1. Пользователь авторизован под ролью Custody\n2. Открыта форма Events(C)',
        'steps': '1. Открыть форму Events(C)\n2. Найти кнопку Update entitlements\n3. Нажать на кнопку',
        'expected_results': '1. Форма Events(C) открыта\n2. Кнопка Update entitlements видна в верхней сетке\n3. Открывается диалог выбора файла Excel',
        'postconditions': 'Диалог загрузки файла открыт',
        'notes': 'Кнопка добавлена для запуска импорта из Excel файла',
        'status': 'pending'
    },
    {
        'id': 'TC-EVENTS-005',
        'title': 'Verify Price Currency renamed to Event CCY',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-05',
        'preconditions': '1. Открыта форма Events(C)',
        'steps': '1. Открыть форму Events(C)\n2. Проверить подпись поля в верхнем гриде',
        'expected_results': '1. Поле переименовано из Price Currency в Event CCY',
        'postconditions': 'Поле переименовано',
        'notes': 'Переименование поля для соответствия новой логике',
        'status': 'pending'
    },
    {
        'id': 'TC-EVENTS-006',
        'title': 'Verify new columns in bottom grid - Amount (Event CCY)',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-10',
        'preconditions': '1. Открыта форма Events(C)\n2. Есть события для отображения',
        'steps': '1. Открыть форму Events(C)\n2. Проверить нижний грид\n3. Найти колонку Amount (Event CCY)',
        'expected_results': '1. Нижний грид отображается\n2. Колонка Amount (Event CCY) присутствует\n3. Значения отображаются корректно',
        'postconditions': 'Колонка отображается',
        'notes': 'Новая колонка для оригинальной суммы события',
        'status': 'pending'
    },
    {
        'id': 'TC-EVENTS-007',
        'title': 'Verify new columns in bottom grid - Event CCY',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-11',
        'preconditions': '1. Открыта форма Events(C)',
        'steps': '1. Открыть форму Events(C)\n2. Проверить нижний грид\n3. Найти колонку Event CCY',
        'expected_results': '1. Колонка Event CCY присутствует\n2. Валюта отображается корректно',
        'postconditions': 'Колонка отображается',
        'notes': 'Новая колонка для валюты оригинальной суммы',
        'status': 'pending'
    },
    {
        'id': 'TC-EVENTS-008',
        'title': 'Verify new columns in bottom grid - Rate',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-13',
        'preconditions': '1. Открыта форма Events(C)',
        'steps': '1. Открыть форму Events(C)\n2. Проверить нижний грид\n3. Найти колонку Rate',
        'expected_results': '1. Колонка Rate присутствует\n2. Курс отображается корректно',
        'postconditions': 'Колонка отображается',
        'notes': 'Новая колонка для курса конвертации',
        'status': 'pending'
    },
    {
        'id': 'TC-EVENTS-009',
        'title': 'Verify new columns in bottom grid - Amount (Payment CCY)',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-12',
        'preconditions': '1. Открыта форма Events(C)',
        'steps': '1. Открыть форму Events(C)\n2. Проверить нижний грид\n3. Найти колонку Amount (Payment CCY)',
        'expected_results': '1. Колонка Amount (Payment CCY) присутствует\n2. Это переименованное поле Amount\n3. Значения отображаются корректно',
        'postconditions': 'Колонка отображается',
        'notes': 'Переименованное поле Amount в Amount (Payment CCY)',
        'status': 'pending'
    },
    {
        'id': 'TC-EVENTS-010',
        'title': 'Verify display of new and old records in grid',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-09',
        'preconditions': '1. Открыта форма Events(C)\n2. Есть старые и новые записи',
        'steps': '1. Открыть форму Events(C)\n2. Проверить отображение старых записей\n3. Проверить отображение новых записей',
        'expected_results': '1. Старые записи отображаются корректно\n2. Новые записи отображаются корректно\n3. Все новые колонки заполнены',
        'postconditions': 'Записи отображаются',
        'notes': 'Проверка отображения всех типов записей',
        'status': 'pending'
    },
    
    # Client Event Payment form
    {
        'id': 'TC-FORM-012',
        'title': 'Verify new fields on Client Event Payment form',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P1',
        'priority_tag': 'prio-high',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-09',
        'preconditions': '1. Открыта форма Client Event Payment',
        'steps': '1. Открыть форму Client Event Payment\n2. Проверить наличие поля Amount (Event CCY)\n3. Проверить наличие поля Event CCY\n4. Проверить наличие поля Rate\n5. Проверить наличие поля Amount (Payment CCY)',
        'expected_results': '1. Форма открыта\n2. Поле Amount (Event CCY) присутствует\n3. Поле Event CCY присутствует\n4. Поле Rate присутствует\n5. Поле Amount (Payment CCY) присутствует',
        'postconditions': 'Форма проверена',
        'notes': 'Все новые поля добавлены на форму',
        'status': 'pending'
    },
    {
        'id': 'TC-FORM-013',
        'title': 'Verify Amount (Event CCY) as information field',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-10',
        'preconditions': '1. Открыта форма Client Event Payment',
        'steps': '1. Открыть форму Client Event Payment\n2. Проверить поле Amount (Event CCY)\n3. Попробовать отредактировать поле',
        'expected_results': '1. Поле Amount (Event CCY) присутствует\n2. Поле редактируемое\n3. Используется как информационное поле',
        'postconditions': 'Поле проверено',
        'notes': 'Оригинальная сумма выплаты из события',
        'status': 'pending'
    },
    {
        'id': 'TC-FORM-014',
        'title': 'Verify Event CCY as information field',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-11',
        'preconditions': '1. Открыта форма Client Event Payment',
        'steps': '1. Открыть форму Client Event Payment\n2. Проверить поле Event CCY\n3. Попробовать отредактировать поле',
        'expected_results': '1. Поле Event CCY присутствует\n2. Поле редактируемое\n3. Используется как информационное поле',
        'postconditions': 'Поле проверено',
        'notes': 'Валюта оригинальной суммы',
        'status': 'pending'
    },
    {
        'id': 'TC-FORM-015',
        'title': 'Verify Rate field filled from Excel file',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-13',
        'preconditions': '1. Открыта форма Client Event Payment\n2. Выполнен импорт из Excel файла',
        'steps': '1. Открыть форму Client Event Payment\n2. Проверить поле Rate\n3. Сравнить с значением из файла',
        'expected_results': '1. Поле Rate заполнено\n2. Значение соответствует файлу\n3. Поле не редактируемое вручную',
        'postconditions': 'Поле проверено',
        'notes': 'Курс конвертации из файла',
        'status': 'pending'
    },
    {
        'id': 'TC-FORM-016',
        'title': 'Verify Amount (Payment CCY) renamed from Amount',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P1',
        'priority_tag': 'prio-high',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-12',
        'preconditions': '1. Открыта форма Client Event Payment',
        'steps': '1. Открыть форму Client Event Payment\n2. Проверить поле Amount (Payment CCY)\n3. Проверить что это переименованное Amount',
        'expected_results': '1. Поле Amount (Payment CCY) присутствует\n2. Это переименованное поле Amount\n3. Значение корректное',
        'postconditions': 'Поле проверено',
        'notes': 'Сумма выплаты в валюте платежа',
        'status': 'pending'
    },
    {
        'id': 'TC-FORM-017',
        'title': 'Verify currency text for Per Piece, Amount, Gross Amount',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P2',
        'priority_tag': 'prio-medium',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-09',
        'preconditions': '1. Открыта форма Client Event Payment',
        'steps': '1. Открыть форму Client Event Payment\n2. Найти поле Per Piece\n3. Найти поле Amount\n4. Найти поле Gross Amount\n5. Проверить отображение валюты',
        'expected_results': '1. Пер Piece имеет нередактируемое значение валюты\n2. Amount имеет нередактируемое значение валюты\n3. Gross Amount имеет нередактируемое значение валюты\n4. Валюта взята из Event CCY',
        'postconditions': 'Поля проверены',
        'notes': 'Добавлено отображение валюты в виде текста',
        'status': 'pending'
    },
    {
        'id': 'TC-FORM-018',
        'title': 'Verify independent editing of Amount/CCY fields',
        'section': 'Events (C)',
        'layer': 'ui',
        'priority': 'P1',
        'priority_tag': 'prio-high',
        'automation': 'manual_only',
        'execution': 'ui',
        'related_req': 'REQ-08',
        'preconditions': '1. Открыта форма Client Event Payment',
        'steps': '1. Открыть форму Client Event Payment\n2. Отредактировать Amount (Event CCY)\n3. Проверить что другие поля не изменились\n4. Отредактировать Amount (Payment CCY)\n5. Проверить что другие поля не изменились\n6. Отредактировать Payment CCY\n7. Проверить что другие поля не изменились\n8. Отредактировать Event CCY\n9. Проверить что другие поля не изменились',
        'expected_results': '1. Amount (Event CCY) отредактирован\n2. Другие поля не изменились\n3. Amount (Payment CCY) отредактирован\n4. Другие поля не изменились\n5. Payment CCY отредактирован\n6. Другие поля не изменились\n7. Event CCY отредактирован\n8. Другие поля не изменились\n9. Все поля редактируются независимо',
        'postconditions': 'Поля проверены',
        'notes': 'Редактирование одного поля не меняет другие',
        'status': 'pending'
    },
]


def create_xlsx(test_cases: list[dict], output_path: Path):
    """Create Excel file with test cases."""
    wb = Workbook()
    ws = wb.active
    ws.title = "Test Cases"
    
    # Headers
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
    
    # Add test cases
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
            tc['preconditions'].replace('\n', ' | '),
            tc['steps'].replace('\n', ' | '),
            tc['expected_results'].replace('\n', ' | '),
            tc['postconditions'],
            tc['notes'],
            tc['status']
        ]
        ws.append(row)
    
    # Set column widths
    widths = {'A': 18, 'B': 55, 'C': 35, 'D': 12, 'E': 12, 'F': 15,
              'G': 15, 'H': 15, 'I': 20, 'J': 50, 'K': 60, 'L': 60,
              'M': 30, 'N': 30, 'O': 12}
    
    for col, width in widths.items():
        ws.column_dimensions[col].width = width
    
    # Wrap text
    wrap_cols = [10, 11, 12]  # J, K, L
    for row_num in range(2, ws.max_row + 1):
        for col_num in wrap_cols:
            cell = ws.cell(row=row_num, column=col_num)
            cell.alignment = Alignment(wrap_text=True, vertical='top')
    
    # Freeze header
    ws.freeze_panes = 'A2'
    
    wb.save(output_path)


def main():
    input_path = Path(sys.argv[1]) if len(sys.argv) > 1 else None
    output_path = Path(sys.argv[2]) if len(sys.argv) > 2 else Path('test_cases_extended.xlsx')
    
    # Use predefined test cases
    test_cases = TEST_CASES
    
    create_xlsx(test_cases, output_path)


if __name__ == "__main__":
    main()
