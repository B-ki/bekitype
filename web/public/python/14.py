import sys


def get_input(path: str) -> list[str]:
    """Read the grid of paper rolls as a list of lines"""
    grid: list[str] = []
    with open(path, "r") as f:
        for line in f:
            grid.append(line.strip())
    return grid


def check_accessible_paper_roll(grid: list[str], i: int, j: int) -> bool:
    """A roll is accessible if it has fewer than 4 rolls around it"""
    up = max(0, j - 1)
    down = min(len(grid) - 1, j + 1)
    right = min(len(grid[0]) - 1, i + 1)
    left = max(0, i - 1)
    count = 0
    for x in range(left, right + 1):
        for y in range(up, down + 1):
            if grid[y][x] == "@" and (x != i or y != j):
                count += 1
                if count >= 4:
                    return False
    return True


def count_accessible_paper_roll(grid: list[str]) -> int:
    """Remove every accessible roll from the grid and count them"""
    count = 0
    accessible_rolls: list[tuple[int, int]] = []
    for j in range(len(grid)):
        for i in range(len(grid[0])):
            if grid[j][i] == "@":
                if check_accessible_paper_roll(grid, i, j):
                    count += 1
                    accessible_rolls.append((i, j))
    for tup in accessible_rolls:
        i, j = tup
        grid[j] = grid[j][:i] + "." + grid[j][i + 1:]
    return count


def main():
    """Remove rolls again and again until none can be removed"""
    path = sys.argv[1] if len(sys.argv) > 1 else "input.txt"
    grid = get_input(path)
    count = 0
    remove = 1
    while remove > 0:
        remove = count_accessible_paper_roll(grid)
        count += remove
    print(count)


if __name__ == "__main__":
    main()
