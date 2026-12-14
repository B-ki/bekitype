import sys


def multiply_all(nb: list[int]) -> int:
    """Multiply all the numbers of the list"""
    result = 1
    for i in nb:
        result *= i
    return result


def can_create_value(value: int, nb: list[int]) -> bool:
    """Check if the numbers can be combined with + and * to reach value"""
    memo = {}

    def backtrack(remaining: list[int]) -> bool:
        """Try every pair of numbers, merged by a sum or a product"""
        state = (tuple(sorted(remaining)))
        if state in memo:
            return memo[state]
        if len(remaining) == 1:
            return remaining[0] == value
        if multiply_all(remaining) < value:
            return False
        if sum(remaining) > value:
            return False
        for i in range(len(remaining)):
            for j in range(i + 1, len(remaining)):
                a, b = remaining[i], remaining[j]
                next_numbers = [remaining[k] for k in range(len(remaining))
                                if k != i and k != j]
                if backtrack(next_numbers + [a + b]):
                    memo[state] = True
                    return True
                if backtrack(next_numbers + [a * b]):
                    memo[state] = True
                    return True
        memo[state] = False
        return False

    return backtrack(sorted(nb, reverse=True))


def get_input(file_path: str) -> list[list[int]]:
    """Read lines like 190: 10 19 into [190, [10, 19]]"""
    all_line_list = []
    with open(file_path, 'r') as f:
        for line in f:
            line_list = []
            line_list.append(int(line.split(":")[0]))
            line_list.append([int(x) for x in line.split(":")[1].split()])
            all_line_list.append(line_list)
    return all_line_list


def count_correct_equation(file_path: str) -> int:
    """Add the test value of every equation that can be solved"""
    count = 0
    for line in get_input(file_path):
        if multiply_all(line[1]) < line[0]:
            continue
        if can_create_value(line[0], line[1]):
            count += line[0]
    return count


def main():
    """Print the total calibration result"""
    path = sys.argv[1] if len(sys.argv) > 1 else "input.txt"
    print(count_correct_equation(path))


if __name__ == "__main__":
    main()
