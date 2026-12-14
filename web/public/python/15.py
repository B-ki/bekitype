import sys
import numpy as np
from collections import deque


def get_score(grid: np.array) -> np.array:
    """Give a unique name to every region of same letters in the grid"""
    rows, cols = grid.shape
    directions = [(-1, 0), (1, 0), (0, -1), (0, 1)]
    visited = np.zeros_like(grid, dtype=bool)
    new_grid = np.empty(grid.shape, dtype=object)
    dict_letter: dict[str, int] = {}

    def bfs_area(sx, sy, letter, new_letter) -> None:
        """Flood fill the region that starts at sx, sy"""
        queue = deque([(sx, sy)])
        while queue:
            x, y = queue.popleft()
            visited[x, y] = True
            new_grid[x, y] = new_letter
            for dx, dy in directions:
                nx, ny = x + dx, y + dy
                if (
                        0 <= nx < rows and 0 <= ny < cols
                        and not visited[(nx, ny)]
                        and grid[nx, ny] == letter
                    ):
                    visited[(nx, ny)] = True
                    queue.append((nx, ny))

    for x in range(rows):
        for y in range(cols):
            if not visited[x, y]:
                letter = grid[x, y]
                if letter in dict_letter:
                    dict_letter[letter] += 1
                    new_str = letter + str(dict_letter[letter])
                else:
                    dict_letter[letter] = 0
                    new_str = letter + "0"
                bfs_area(x, y, letter, new_str)
    return new_grid


def get_input(file_path: str) -> np.array:
    """Transform an input like RRRRIICCFF / MIIISIJEEE into a numpy array"""
    with open(file_path, 'r') as f:
        lines = f.readlines()
    return np.array([list(line.strip()) for line in lines])


def work(file_path: str) -> None:
    """Read the garden and print its regions"""
    data = get_input(file_path)
    print(data)
    print(get_score(data))


def main():
    """Print the regions of the file given in argument"""
    path = sys.argv[1] if len(sys.argv) > 1 else 'input.txt'
    work(path)


if __name__ == "__main__":
    main()
