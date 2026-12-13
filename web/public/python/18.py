import sys
from typing import List
from typing import Tuple


def read_input(file_path: str) -> List[Tuple[int, int]]:
    """Create a list of (time, distance) from a file"""
    times: List[int] = []
    distance: List[int] = []
    with open(file_path, 'r') as file:
        for line in file:
            if line[0] == 'T':
                times = list(map(int, line.split()[1:]))
            elif line[0] == 'D':
                distance = list(map(int, line.split()[1:]))
    return list(zip(times, distance))


def get_number_win(tup: Tuple[int, int]) -> int:
    """Estimate how many ways there are to beat the record"""
    tot_sol: int = 0
    for s in range(0, tup[0]):
        if s * (tup[0] - s) > tup[1]:
            tot_sol += 1
    return tot_sol


def multiply(numbers: List[int]) -> int:
    """Multiply all the numbers of the list"""
    res: int = 1
    for e in numbers:
        res *= e
    return res


def main():
    """Print the product of the number of ways to win each race"""
    path = sys.argv[1] if len(sys.argv) > 1 else "input.txt"
    matrix: List[Tuple[int, int]] = read_input(path)
    list_nb_sol: List[int] = []
    for tup in matrix:
        list_nb_sol.append(get_number_win(tup))
    print(multiply(list_nb_sol))


if __name__ == "__main__":
    main()
