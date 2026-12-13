import sys


def check_if_0_reached(position: int, move_tuple: tuple) -> int:
    """Count how many times the dial passes on 0 during a move"""
    direction, steps = move_tuple
    if direction == 'L':
        position = (100 - position) % 100
    return (position + steps) // 100


def move_dial(start_position: int, move_tuple: tuple) -> int:
    """Turn the dial left or right and return its new position"""
    if move_tuple[0] == 'L':
        return (start_position - move_tuple[1]) % 100
    elif move_tuple[0] == 'R':
        return (start_position + move_tuple[1]) % 100
    else:
        return -1


def loop_over_input(tuple_list: list[tuple]) -> int:
    """Apply every move, starting at 50, and count the passes on 0"""
    count = 0
    position = 50
    for tup in tuple_list:
        count += check_if_0_reached(position, tup)
        position = move_dial(position, tup)
    return count


def get_input_list(path: str) -> list[tuple]:
    """Read lines like L68 into tuples like ('L', 68)"""
    with open(path, 'r') as file:
        lines = file.readlines()
    tuple_list: list[tuple] = []
    for line in lines:
        tuple_list.append((line[0], int(line[1:])))
    return tuple_list


def main():
    """Print the number of times the dial passes on 0"""
    path = sys.argv[1] if len(sys.argv) > 1 else 'input.txt'
    print(loop_over_input(get_input_list(path)))


if __name__ == "__main__":
    main()
