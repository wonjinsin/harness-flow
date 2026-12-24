"""What a session says about itself, from its own pane."""


def status(tools, phase, note):
    """The kind of the session that reported, or None in a pane that cos did not open."""

    def report(sessions):
        session = sessions.get(tools.caller)
        if session is None:
            return None
        session.report(phase, note)
        return session.kind

    return tools.ledger.update(report)
