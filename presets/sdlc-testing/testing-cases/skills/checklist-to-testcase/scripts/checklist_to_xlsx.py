#!/usr/bin/env python3
"""
Convert checklist items from markdown to Excel test cases.
Extends checklist items with full test case structure.
"""
import sys
import re
from pathlib import Path
from openpyxl import Workbook, load_workbook
from openpyxl.styles import Font, PatternFill, Alignment


def parse_checklist(markdown_content: str) -> list[dict]:
    """Parse checklist items from markdown."""
    items = []
    current_section = ""
    case_num = 1
    
    lines = markdown_content.split('\n')
    
    for line in lines:
        # Detect section headers (## Лист: Test Cases or ## Section Name)
        if line.startswith('## Лист:') or line.startswith('## '):
            if 'Test Cases' in line:
                current_section = "Test Cases"
            else:
                current_section = line.replace('## ', '').strip()
            continue
        
        # Detect test case rows in tables - look for numeric IDs
        if '|' in line and case_num <= 100:
            parts = [p.strip() for p in line.split('|') if p.strip()]
            if len(parts) >= 3:
                # Check if first part is a number
                first_part = parts[0]
                if first_part.isdigit():
                    tc_id = first_part
                    description = parts[1] if len(parts) > 1 else ""
                    expected = parts[2] if len(parts) > 2 else ""
                    
                    # Skip header-like rows
                    if description and not description.lower().startswith('case') and len(description) > 5:
                        items.append({
                            'id': tc_id,
                            'section': current_section,
                            'description': description,
                            'expected_result': expected,
                            'status': 'passed' if 'passed' in line.lower() else 'pending'
                        })
                        case_num += 1
    
    return items


def extend_to_testcase(item: dict, req_mapping: dict) -> dict:
    """Extend checklist item to full test case structure."""
    section = item['section']
    desc = item['description']
    
    # Determine layer based on section
    layer = 'ui'
    if 'import' in desc.lower() or 'DEPOX' in section or 'Internal accounting' in section:
        layer = 'api'
    elif 'report' in section.lower() or 'Tax Register' in section or 'Form 405' in section:
        layer = 'ui'
    elif 'flows' in section.lower():
        layer = 'ui'
    
    # Determine priority
    priority = 'P2'
    priority_tag = 'prio-medium'
    if 'Update entitlements' in section or 'import' in desc.lower():
        priority = 'P1'
        priority_tag = 'prio-high'
    elif 'Internal accounting' in section:
        priority = 'P2'
        priority_tag = 'prio-medium'
    elif 'report' in section.lower():
        priority = 'P2'
        priority_tag = 'prio-medium'
    
    # Generate steps from description
    steps = []
    expected_results = []
    
    if 'Check import' in desc or 'Check filling' in desc:
        steps = [
            "Подготовить тестовые данные в DEPOX",
            "Выполнить импорт событий из DEPOX в SOBOS",
            "Проверить заполнение полей в системе"
        ]
        expected_results = [
            "Тестовые данные созданы",
            "Импорт выполнен успешно без ошибок",
            f"Поля заполнены корректно: {desc}"
        ]
    elif 'Check changes' in desc or 'has been added' in desc:
        steps = [
            "Открыть форму/экран в SOBOS",
            "Найти новый элемент/поле",
            "Проверить корректность отображения"
        ]
        expected_results = [
            "Форма открыта",
            "Новый элемент найден",
            f"Элемент отображается корректно: {desc}"
        ]
    elif 'Check' in desc and 'button' in desc.lower():
        steps = [
            "Войти в систему под ролью Custody",
            "Перейти на форму Events(C)",
            "Найти кнопку 'Update entitlements'",
            "Нажать на кнопку"
        ]
        expected_results = [
            "Пользователь авторизован",
            "Форма открыта",
            "Кнопка видна и доступна",
            "Открыт диалог загрузки файла"
        ]
    elif 'Check error' in desc:
        steps = [
            "Подготовить некорректный файл/данные",
            "Выполнить импорт",
            "Проверить отображение ошибки"
        ]
        expected_results = [
            "Файл подготовлен",
            "Импорт не выполнен",
            "В гриде отображается ошибка с описанием"
        ]
    elif 'Internal accounting' in section:
        steps = [
            "Создать ентайтлмент с типом события из таблицы",
            "Выполнить проводки во внутреннем учете",
            "Проверить проводки по счетам"
        ]
        expected_results = [
            "Ентайтлмент создан",
            "Проводки сформированы",
            "Проводки соответствуют MPD для типа события"
        ]
    elif 'Check new' in desc or 'Script creates' in desc:
        steps = [
            "Выполнить скрипт создания потоков",
            "Проверить создание потоков в системе",
            "Проверить атрибуты созданных потоков"
        ]
        expected_results = [
            "Скрипт выполнен успешно",
            "Потоки созданы",
            "Атрибуты потоков корректны"
        ]
    else:
        # Generic steps
        steps = [
            "Подготовить тестовые данные",
            "Выполнить действие",
            "Проверить результат"
        ]
        expected_results = [
            "Данные подготовлены",
            "Действие выполнено",
            f"Результат соответствует: {item['expected_result']}"
        ]
    
    # Map to requirements
    related_req = []
    if 'DEPOX' in section or 'import' in desc.lower():
        related_req = ['REQ-01', 'REQ-14']
    elif 'Update entitlements' in section:
        related_req = ['REQ-15', 'REQ-16', 'REQ-17']
    elif 'flows' in section.lower():
        related_req = ['REQ-02', 'REQ-03', 'REQ-04']
    elif 'Tax Register' in section:
        related_req = ['REQ-25']
    elif 'payment report' in section.lower():
        related_req = ['REQ-26']
    elif 'Internal accounting' in section:
        related_req = ['REQ-23']
    else:
        related_req = ['REQ-09']
    
    return {
        'id': f"TC-{section.replace(' ', '-').upper()[:20]}-{item['id'].zfill(3)}",
        'title': desc[:100],
        'section': section,
        'layer': layer,
        'layer_tag': f'layer-{layer}',
        'priority': priority,
        'priority_tag': priority_tag,
        'automation': 'manual_only',
        'execution': 'ui' if layer == 'ui' else 'api-only',
        'related_req': ','.join(related_req),
        'preconditions': 'Пользователь авторизован в системе SOBOS с необходимыми правами',
        'steps': '; '.join(steps),
        'expected_results': '; '.join(expected_results),
        'postconditions': 'Система в исходном состоянии',
        'notes': f"Источник: чек-лист, раздел {section}",
        'status': item['status']
    }


def create_xlsx(test_cases: list[dict], output_path: Path):
    """Create Excel file with test cases."""
    wb = Workbook()
    ws = wb.active
    ws.title = "Test Cases"
    
    # Headers
    headers = [
        'ID', 'Title', 'Section', 'Layer', 'Priority', 'Automation', 
        'Execution', 'Related REQ', 'Preconditions', 'Steps', 
        'Expected Results', 'Postconditions', 'Notes', 'Status'
    ]
    
    ws.append(headers)
    
    # Style headers
    for cell in ws[1]:
        cell.font = Font(bold=True)
        cell.fill = PatternFill(start_color="4472C4", end_color="4472C4", fill_type="solid")
        cell.font = Font(bold=True, color="FFFFFF")
        cell.alignment = Alignment(horizontal='center')
    
    # Add test cases
    for tc in test_cases:
        row = [
            tc['id'],
            tc['title'],
            tc['section'],
            tc['layer'],
            tc['priority'],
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
    
    # Adjust column widths
    column_widths = {
        'A': 15, 'B': 50, 'C': 30, 'D': 10, 'E': 10, 'F': 15,
        'G': 15, 'H': 20, 'I': 60, 'J': 80, 'K': 80, 'L': 40, 'M': 40, 'N': 15
    }
    
    for col, width in column_widths.items():
        ws.column_dimensions[col].width = width
    
    # Wrap text for long columns
    columns_to_wrap = [9, 11, 13]  # J (Steps), K (Expected), I (Preconditions) - 1-indexed
    for col_num in columns_to_wrap:
        for row_num in range(2, ws.max_row + 1):
            cell = ws.cell(row=row_num, column=col_num)
            cell.alignment = Alignment(wrap_text=True, vertical='top')
    
    # Freeze header row
    ws.freeze_panes = 'A2'
    
    wb.save(output_path)


def main():
    if len(sys.argv) < 3:
        print("Usage: python checklist_to_xlsx.py <checklist.md> <output.xlsx>")
        sys.exit(1)
    
    input_path = Path(sys.argv[1])
    output_path = Path(sys.argv[2])
    
    if not input_path.exists():
        print(f"File not found: {input_path}")
        sys.exit(1)
    
    content = input_path.read_text(encoding='utf-8')
    items = parse_checklist(content)
    
    test_cases = []
    for item in items:
        tc = extend_to_testcase(item, {})
        test_cases.append(tc)
    
    create_xlsx(test_cases, output_path)


if __name__ == "__main__":
    main()
