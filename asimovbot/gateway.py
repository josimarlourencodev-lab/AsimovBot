"""Entrada do gateway: sobe o servidor HTTP e carrega os plugins."""

from __future__ import annotations

import logging
import os
from wsgiref.simple_server import make_server

from asimovbot import config
from asimovbot.core.engine import Engine
from asimovbot.httpapi.server import Server
from asimovbot.plugins.manager import Manager


def main() -> None:
    cfg = config.load()
    os.makedirs(cfg["data_dir"], exist_ok=True)
    manager = Manager(cfg)
    manager.load()
    engine = Engine(cfg, manager)
    app = Server(cfg, engine, manager)

    host, _, port = cfg["listen"].rpartition(":")
    httpd = make_server(host or "0.0.0.0", int(port), app)
    logging.basicConfig(level=logging.INFO)
    logging.info("gateway Python em %s", cfg["listen"])
    try:
        httpd.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        httpd.server_close()
        manager.close()


if __name__ == "__main__":
    main()
