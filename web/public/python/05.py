import numpy as np
from collections import deque


def find_path(grid: np.array) -> int:
    """Count the summits reachable from each 0 cell of the grid"""
    rows, cols = grid.shape
    directions = [(-1, 0), (1, 0), (0, -1), (0, 1)]

    def bfs(start) -> int:
        """Breadth first search from a start cell, count the 9 reached"""
        queue = deque([start])
        visited = np.zeros_like(grid, dtype=bool)
        visited[start] = True
        summit_count = 0
        while queue:
            x, y = queue.popleft()
            if grid[x, y] == 9:
                summit_count += 1
            for dx, dy in directions:
                nx, ny = x + dx, y + dy
                if 0 <= nx < rows and 0 <= ny < cols and not visited[nx, ny]:
                    if grid[nx, ny] - grid[x, y] == 1:
                        visited[nx, ny] = True
                        queue.append((nx, ny))
        return summit_count

    starts = np.argwhere(grid == 0)
    all_count = 0
    for start in starts:
        all_count += bfs(tuple(start))
    return all_count


def get_input(file_path: str) -> np.array:
    """Transform a text input like 0123 / 1234 into a numpy array"""
    with open(file_path, 'r') as f:
        return np.array([[int(i) for i in line.strip()] for line in f.readlines()])


def work(file_path: str) -> None:
    """Read the grid and print the number of reachable summits"""
    input_data = get_input(file_path)
    print(input_data)
    print(find_path(input_data))


def main():
    """Run the example, then the real input"""
    work('example.txt')
    work('input.txt')


if __name__ == "__main__":
    main()
