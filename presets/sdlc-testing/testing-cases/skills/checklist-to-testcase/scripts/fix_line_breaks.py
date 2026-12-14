#!/usr/bin/env python3
"""
Replace semicolon-separated values with line breaks in Steps and Expected Results columns.
"""
from openpyxl import load_workbook
from openpyxl.styles import Alignment

input_path = 'C:/Users/anna.sever/Desktop/codescope/сити/результаты/test_cases_from_checklist.xlsx'
output_path = 'C:/Users/anna.sever/Desktop/codescope/сити/результаты/test_cases_from_checklist.xlsx'

wb = load_workbook(input_path)
ws = wb.active

# Find column indices
col_steps = None
col_expected = None
col_preconditions = None

for col_idx, cell in enumerate(ws[1], 1):
    if cell.value == 'Steps':
        col_steps = col_idx
    elif cell.value == 'Expected Results':
        col_expected = col_idx
    elif cell.value == 'Preconditions':
        col_preconditions = col_idx

print(f'Columns: Steps={col_steps}, Expected={col_expected}, Preconditions={col_preconditions}')

# Replace ; with line break in Steps, Expected Results, and Preconditions
for row_num in range(2, ws.max_row + 1):
    # Process Steps
    if col_steps:
        cell = ws.cell(row=row_num, column=col_steps)
        if cell.value and ';' in str(cell.value):
            cell.value = cell.value.replace('; ', '\n')
            cell.alignment = Alignment(wrap_text=True, vertical='top')
    
    # Process Expected Results
    if col_expected:
        cell = ws.cell(row=row_num, column=col_expected)
        if cell.value and ';' in str(cell.value):
            cell.value = cell.value.replace('; ', '\n')
            cell.alignment = Alignment(wrap_text=True, vertical='top')
    
    # Process Preconditions
    if col_preconditions:
        cell = ws.cell(row=row_num, column=col_preconditions)
        if cell.value and '|' in str(cell.value):
            cell.value = cell.value.replace(' | ', '\n')
            cell.alignment = Alignment(wrap_text=True, vertical='top')

wb.save(output_path)
print(f'Updated {ws.max_row - 1} test cases')
print(f'Saved to: {output_path}')
