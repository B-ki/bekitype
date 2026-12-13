import sys


def parse_one_input(line: str) -> dict:
    """Read a game and keep the highest count seen for each color"""
    line = line.strip()
    result = {'n': 0, 'red': 0, 'green': 0, 'blue': 0}
    colon = line.split(':')
    indexes = colon[0].split(' ')
    result['n'] = int(indexes[1])
    draws = colon[1].split(';')
    for draw in draws:
        colors = draw.split(',')
        for color in colors:
            color = color[1:]
            words = color.split(' ')
            if result[words[1]] < int(words[0]):
                result[words[1]] = int(words[0])
    return result


def check_if_right(game: dict) -> int:
    """Return the game number if the bag could hold these cubes"""
    if game['red'] <= 12 and game['green'] <= 13 and game['blue'] <= 14:
        return int(game['n'])
    return 0


def get_power(game: dict) -> int:
    """Multiply the fewest cubes of each color needed for the game"""
    return game['red'] * game['green'] * game['blue']


def calculate(lines: list) -> int:
    """Add the power of every game"""
    sum_power = 0
    for line in lines:
        sum_power += get_power(parse_one_input(line))
    return sum_power


def main():
    """Print the sum of the powers of all the games"""
    path = sys.argv[1] if len(sys.argv) > 1 else 'input.txt'
    with open(path, 'r') as file:
        lines = file.readlines()
    print(calculate(lines))


if __name__ == "__main__":
    main()
