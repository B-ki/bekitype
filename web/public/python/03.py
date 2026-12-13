from itertools import combinations


def get_all_antennas(list_lines: list[str]) -> dict:
    """Group the position of every antenna by its character"""
    antennas = {}
    max_x = len(list_lines[0])
    max_y = len(list_lines)
    for x in range(max_x):
        for y in range(max_y):
            char = list_lines[y][x]
            if char != ".":
                if char not in antennas:
                    antennas[char] = [(x, y)]
                else:
                    antennas[char].append((x, y))
    return antennas


def check_tuple_in_map(x: int, y: int, max_x: int, max_y: int,
                       set_antinodes: set) -> bool:
    """Check that a point is inside the map and not already counted"""
    if x < 0 or y < 0:
        return False
    if x >= max_x or y >= max_y:
        return False
    if (x, y) in set_antinodes:
        return False
    return True


def count_antinodes(list_lines: list[str]) -> int:
    """Count the antinodes created by each pair of identical antennas"""
    count = 0
    max_x = len(list_lines[0])
    max_y = len(list_lines)
    dict_antennas = get_all_antennas(list_lines)
    set_antinodes = set()
    for char, list_tuple in dict_antennas.items():
        for first, second in combinations(list_tuple, 2):
            x1, y1 = first
            x2, y2 = second
            opposite1 = (x2 + x2 - x1, y2 + y2 - y1)
            opposite2 = (x1 + x1 - x2, y1 + y1 - y2)
            for point in (opposite1, opposite2):
                if check_tuple_in_map(point[0], point[1], max_x, max_y,
                                      set_antinodes):
                    set_antinodes.add(point)
                    count += 1
    return count


def get_input(file_path: str) -> list[str]:
    """Get the map as a list of lines"""
    list_lines: list[str] = []
    with open(file_path, "r") as file:
        for line in file:
            list_lines.append(line.strip())
    return list_lines


def main():
    """Print the number of antinodes"""
    print(count_antinodes(get_input("input.txt")))


if __name__ == "__main__":
    main()
