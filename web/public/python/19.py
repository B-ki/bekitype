import sys
from typing import List


def read_matrix_from_file_path(file_path: str) -> List[List[int]]:
    """Create a matrix of integers from a file"""
    matrix: List[List[int]] = []
    with open(file_path, 'r') as file:
        for line in file:
            row = [int(x) for x in line.split()]
            matrix.append(row)
    return matrix


def translate_with_mat(value: int, mat: List[List[int]]) -> int:
    """Get a destination value from a map"""
    for l in mat:
        if value >= l[1] and value < l[1] + l[2]:
            return value - l[1] + l[0]
    return value


def seed_to_location(value: int, matrixes: List[List[List[int]]]) -> int:
    """Get the location of one seed"""
    result = value
    for matrix in matrixes:
        result = translate_with_mat(result, matrix)
    return result


def main():
    """Print the lowest location of all the seeds"""
    folder = sys.argv[1] if len(sys.argv) > 1 else "input"
    names = ["seed-to-soil", "soil-to-fertilizer", "fertilizer-to-water",
             "water-to-light", "light-to-temperature",
             "temperature-to-humidity", "humidity-to-location"]
    seeds = open(f"{folder}/seeds", 'r').readline().split()
    seeds = [int(x) for x in seeds]
    all_map = [read_matrix_from_file_path(f"{folder}/{n}") for n in names]
    locations: List[int] = []
    for s in seeds:
        locations.append(seed_to_location(s, all_map))
    print(min(locations))


if __name__ == "__main__":
    main()
