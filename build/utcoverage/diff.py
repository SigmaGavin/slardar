import argparse


class Coverage:
    def __init__(self, line_num: str, func_name: str, percentage: float):
        self.line_num = line_num
        self.func_name = func_name
        self.percentage = percentage


def parse_line(line: str) -> Coverage:
    """
        horizon.ai/auto/pipeline/dp_service/cmd/docs/docs.go:51:				ReadDoc					0.0%
        horizon.ai/auto/pipeline/dp_service/cmd/docs/docs.go:73:				init					100.0%
        horizon.ai/auto/pipeline/dp_service/utils/timeutil.go:20:				ToTimeStamp				0.0%
        total:											(statements)				2.8%
    :param line:
    :return:
    """
    line_contents = line.split()
    if len(line_contents) < 3:
        return Coverage("", "", 0)
    percent_str = line_contents[2].strip().rstrip("%")
    percent = float(percent_str)
    return Coverage(line_contents[0].strip(), line_contents[1].strip(), percent)


def calculate_diff(new_result: str, old_result: str) -> list:
    """
    calculate difference of two release of gitlab project
    :param new_result:
    :param old_result:
    :return:
    """
    old_func = {}
    diff_result = []
    with open(old_result, "r") as fs_old_result:
        for line in fs_old_result.readlines():
            _coverage = parse_line(line)
            old_func[_coverage.func_name] = _coverage.percentage
    with open(new_result, "r") as fs_new_result:
        for line in fs_new_result.readlines():
            _coverage = parse_line(line)
            if _coverage.func_name not in old_func:
                diff_result.append(_coverage)
    return diff_result


def save_diff(diff_result: list, diff_file: str):
    """

    :param diff_result:
    :param diff_file:
    :return:
    """
    total_cov = 0.0
    with open(diff_file, "w") as fs_diff_file:
        for _diff in diff_result:
            total_cov += _diff.percentage
            fs_diff_file.writelines("%s\t%s\t%.1f%%\n" % (_diff.line_num, _diff.func_name, _diff.percentage))
        average_cov = total_cov / len(diff_result)
        fs_diff_file.writelines("%s\t%s\t%.1f%%\n" % ("total:", "(statements)", average_cov))


def getArgs():
    parse = argparse.ArgumentParser()
    parse.add_argument("-new_file", type=str, default="coverage-dp_service-1.0.14.txt")
    parse.add_argument("-old_file", type=str, default="coverage-dp_service-0.9.39.txt")
    _args = parse.parse_args()
    return vars(_args)


if __name__ == '__main__':
    args = getArgs()
    _new_file = args["new_file"]
    _old_file = args["old_file"]

    diff_file = "diff-%s-%s.txt" % (_new_file.rstrip(".txt"), _old_file.rstrip(".txt"))
    _diff_result = calculate_diff(_new_file, _old_file)
    save_diff(_diff_result, diff_file)
