"""The answer a check gives, and the two ways of giving it."""


class Verdict(SystemExit):
    """The answer a check gives, raised so that it stops the check where it is.

    It is a SystemExit, so a check's own `except Exception` cannot catch a
    verdict given inside it and carry on as if nothing had been said. The word
    and the reason travel with it instead of being printed, so one process can
    judge many files (--batch) and a check can ask another one in process
    (picture_verdict) without capturing what it printed.
    """

    def __init__(self, word, reason):
        super().__init__(0 if word == "OK" else 1)
        self.word = word
        self.reason = reason


def fail(msg):
    raise Verdict("FAIL", msg)


def ok(msg):
    raise Verdict("OK", msg)
