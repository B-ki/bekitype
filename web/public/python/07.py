import sys


def get_input(file_path: str) -> list[str]:
    """Get the word search as a list of lines"""
    lines = []
    with open(file_path, 'r') as f:
        for line in f:
            lines.append(line.strip())
    return lines


def get_diagonals(lines: list[str], x: int, y: int) -> tuple[str, str]:
    """Get the two diagonals of the 3x3 square starting at x, y"""
    first_diag = ""
    for k in range(3):
        first_diag += lines[y + k][x + k]
    second_diag = ""
    for k in range(3):
        second_diag += lines[y + 2 - k][x + k]
    return first_diag, second_diag


def is_mas(diagonal: str) -> bool:
    """A diagonal is good if it reads MAS or SAM"""
    return diagonal == "MAS" or diagonal == "SAM"


def get_all_3x3_squares(lines: list[str]) -> int:
    """Count the 3x3 squares that draw an X-MAS"""
    count = 0
    max_x = len(lines[0])
    max_y = len(lines)
    for x in range(0, max_x - 2):
        for y in range(0, max_y - 2):
            if lines[y + 1][x + 1] != "A":
                continue
            first_diag, second_diag = get_diagonals(lines, x, y)
            if is_mas(first_diag) and is_mas(second_diag):
                count += 1
    return count


def main():
    """Print the number of X-MAS in the grid"""
    path = sys.argv[1] if len(sys.argv) > 1 else "input.txt"
    print(get_all_3x3_squares(get_input(path)))


if __name__ == "__main__":
    main()
