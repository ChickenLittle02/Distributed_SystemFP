"""Pantalla local del origen (F1-R12).

Responsabilidad: arrancar un origen y dos bordes, y servir una página
donde se listan los archivos de contenido/ y se pueden agregar, modificar
y eliminar. Agregar solo hace que el origen vuelva a leer el disco.
Modificar y eliminar avisan a los bordes con invalidar. La página no
escribe el historial: esa línea la deja el origen al invalidar.
Muestra la caché de cada borde leyendo estado() (F1-S13, solo lectura)
y trae un cliente simulado (F1-S14): se elige un borde y un recurso y el
pedido pasa por el Cliente de siempre, que escribe solicitud y respuesta.
El cliente simulado no escribe en el origen. No usa un framework ni una
dependencia nueva: el servidor es el de la biblioteca estándar.
"""

from __future__ import annotations

import dataclasses
import html
import uuid
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import Any, Dict, List, Optional
from urllib.parse import parse_qs, urlparse

import ray

from fase1.borde import Borde
from fase1.cliente import Cliente
from fase1.config import Config
from fase1.origen import Origen

_RAIZ = Path(__file__).resolve().parent.parent
_DIR_CONTENIDO = _RAIZ / "contenido"
_PUERTO = 8765
# Tope del texto de un archivo que se escribe desde el formulario.
_MAX_BYTES = 64 * 1024

_origen: Any = None
_bordes: Dict[str, Any] = {}
# Un cliente por borde: cada uno prueba primero «su» borde y, si no
# responde, el selector pasa al otro. Son el mismo Cliente de siempre.
_clientes: Dict[str, Any] = {}
_aviso = ""
_ultimo: Dict[str, Any] = {}


def _nombre_seguro(recurso: str) -> bool:
    """True si el nombre es un archivo suelto, sin carpetas ni '..'."""
    if not recurso or recurso != Path(recurso).name:
        return False
    if recurso in (".", "..") or ".." in recurso or "/" in recurso or "\\" in recurso:
        return False
    return True


def _pedido_id() -> str:
    """Un id corto para la llamada a invalidar. La página no lo anota."""
    return uuid.uuid4().hex[:6]


def _ruta(recurso: str) -> Optional[Path]:
    """Ruta dentro de contenido/, o None si el nombre no es seguro."""
    if not _nombre_seguro(recurso):
        return None
    return _DIR_CONTENIDO / recurso


def agregar(origen: Any, nombre: str, texto: str) -> str:
    """Crea un archivo nuevo y el origen lee su versión. No avisa a los bordes.

    Entra: el actor origen, el nombre y el texto.
    Sale: una frase para mostrar en la página.
    Si el otro nodo no contesta: no llega a leer la versión; el archivo
    queda en disco y la frase lo dice.
    """
    ruta = _ruta(nombre)
    if ruta is None:
        return "El nombre no sirve: tiene que ser solo el archivo, sin carpetas."
    if ruta.exists():
        return "Ese archivo ya está. Para cambiarlo usa Modificar."
    datos = texto.replace("\r\n", "\n").encode("utf-8")
    if len(datos) > _MAX_BYTES:
        return "El texto es demasiado largo."
    _DIR_CONTENIDO.mkdir(parents=True, exist_ok=True)
    ruta.write_bytes(datos)
    try:
        fresco = ray.get(origen.refrescar.remote(nombre))
    except Exception:
        return "El archivo quedó en disco, pero el origen no pudo leerlo."
    if not fresco.get("existe"):
        return "El archivo quedó en disco, pero el origen no lo ve."
    return (f"Agregado {nombre}, versión {fresco['version']}. "
            "No se avisó a los bordes: ninguno tiene esta copia.")


def modificar(origen: Any, nombre: str, texto: str) -> str:
    """Reemplaza el archivo y el origen avisa a los bordes.

    Entra: el actor origen, el nombre y el texto nuevo.
    Sale: una frase para la página, con la versión y los bordes avisados.
    Si el otro nodo no contesta: ese borde no entra en la lista que
    devuelve invalidar.
    """
    ruta = _ruta(nombre)
    if ruta is None:
        return "El nombre no sirve: tiene que ser solo el archivo, sin carpetas."
    if not ruta.is_file():
        return "Ese archivo no está."
    datos = texto.replace("\r\n", "\n").encode("utf-8")
    if len(datos) > _MAX_BYTES:
        return "El texto es demasiado largo."
    ruta.write_bytes(datos)
    aviso = ray.get(origen.invalidar.remote(_pedido_id(), nombre))
    bordes = ", ".join(aviso["bordes"]) if aviso["bordes"] else "ninguno"
    return (f"Modificado {nombre}, versión {aviso['version']}. "
            f"Se avisó a: {bordes}.")


def eliminar(origen: Any, nombre: str) -> str:
    """Borra el archivo y el origen avisa a los bordes.

    Entra: el actor origen y el nombre.
    Sale: una frase para la página.
    Si el otro nodo no contesta: ese borde no entra en la lista.
    """
    ruta = _ruta(nombre)
    if ruta is None:
        return "El nombre no sirve: tiene que ser solo el archivo, sin carpetas."
    if not ruta.is_file():
        return "Ese archivo no está."
    ruta.unlink()
    aviso = ray.get(origen.invalidar.remote(_pedido_id(), nombre))
    bordes = ", ".join(aviso["bordes"]) if aviso["bordes"] else "ninguno"
    return f"Eliminado {nombre}. Se avisó a: {bordes}."


def caches(bordes: Dict[str, Any]) -> Dict[str, Optional[Dict[str, Any]]]:
    """Lee estado() de cada borde. Solo lectura: no es un pedido.

    Entra: dict nombre -> handle del borde.
    Sale: nombre -> estado() del borde, o None si no contestó.
    Si el otro nodo no contesta: ese borde queda en None y la página dice
    que no responde; no se espera más de dos segundos por borde.
    """
    salida: Dict[str, Optional[Dict[str, Any]]] = {}
    for nombre, borde in bordes.items():
        try:
            ref = borde.estado.remote()
            listos, _ = ray.wait([ref], timeout=2.0)
            salida[nombre] = ray.get(listos[0]) if listos else None
        except Exception:
            salida[nombre] = None
    return salida


def pedir(clientes: Dict[str, Any], borde: str, recurso: str) -> Dict[str, Any]:
    """Pide un recurso como cliente simulado, empezando por el borde elegido.

    Entra: los clientes por borde, el borde elegido y el recurso.
    Sale: la respuesta del Cliente (resultado, version, fuente, pedido_id)
    o {"error": frase} si el borde o el nombre no sirven.
    Si el otro nodo no contesta: el Cliente pasa al otro borde; si ninguno
    entrega, el resultado es rechaza. No escribe en el origen.
    """
    if borde not in clientes:
        return {"error": "Ese borde no existe."}
    if not _nombre_seguro(recurso):
        return {"error": "El nombre no sirve: tiene que ser solo el archivo."}
    r = ray.get(clientes[borde].pedir.remote(recurso))
    return {"resultado": r["resultado"], "version": r.get("version"),
            "fuente": r.get("fuente"), "pedido_id": r["pedido_id"],
            "recurso": recurso, "elegido": borde}


def _seccion_caches(estados: Dict[str, Optional[Dict[str, Any]]]) -> str:
    """HTML de la caché de cada borde (F1-S13)."""
    bloques = []
    for nombre, copias in estados.items():
        if copias is None:
            filas = "<tr><td colspan='3'>No responde.</td></tr>"
        elif not copias:
            filas = "<tr><td colspan='3'>Sin copias.</td></tr>"
        else:
            filas = "\n".join(
                f"<tr><td>{html.escape(rec)}</td><td>{info['version']}</td>"
                f"<td class='{info['estado']}'>{info['estado']}</td></tr>"
                for rec, info in copias.items())
        bloques.append(f"""
  <h3>{html.escape(nombre)}</h3>
  <table><tr><th>Recurso</th><th>Versión</th><th>Estado</th></tr>{filas}</table>""")
    return "\n".join(bloques)


def _seccion_cliente(nombres: List[str], ultimo: Dict[str, Any]) -> str:
    """HTML del cliente simulado y de su último resultado (F1-S14)."""
    opciones = "".join(f"<option>{html.escape(n)}</option>" for n in nombres)
    if not ultimo:
        res = ""
    elif "error" in ultimo:
        res = f"<p class='aviso'>{html.escape(ultimo['error'])}</p>"
    else:
        ver = "—" if ultimo["version"] is None else ultimo["version"]
        res = (f"<p class='aviso'>Pedido {html.escape(ultimo['pedido_id'])} de "
               f"<code>{html.escape(ultimo['recurso'])}</code> empezando por "
               f"{html.escape(ultimo['elegido'])}: <b>{html.escape(str(ultimo['resultado']))}</b>, "
               f"versión {ver}, fuente {html.escape(str(ultimo['fuente']))}.</p>")
    return f"""
  <h2>Cliente simulado</h2>
  <form method="post" action="/pedir">
    <p><label>Borde <select name="borde">{opciones}</select></label>
    <label>Recurso <input name="nombre" required></label>
    <button type="submit">Pedir</button></p>
  </form>
  {res}"""


def _texto_de(nombre: str) -> str:
    """Lee el archivo como texto para mostrarlo en el formulario."""
    ruta = _ruta(nombre)
    if ruta is None or not ruta.is_file():
        return ""
    return ruta.read_text(encoding="utf-8", errors="replace")


def _pagina(archivos: List[Dict[str, Any]], aviso: str,
            estados: Optional[Dict[str, Optional[Dict[str, Any]]]] = None,
            ultimo: Optional[Dict[str, Any]] = None) -> bytes:
    """Arma el HTML de la pantalla: origen, caché de los bordes y cliente."""
    estados = estados or {}
    filas = []
    for archivo in archivos:
        nombre = archivo["recurso"]
        version = archivo["version"]
        version_txt = "sin leer" if version is None else str(version)
        seguro = html.escape(nombre, quote=True)
        texto = html.escape(_texto_de(nombre))
        filas.append(f"""
        <tr>
          <td>{seguro}</td>
          <td>{html.escape(version_txt)}</td>
          <td>
            <form method="post" action="/modificar">
              <input type="hidden" name="nombre" value="{seguro}">
              <textarea name="texto" rows="3" cols="48">{texto}</textarea>
              <button type="submit">Modificar</button>
            </form>
            <form method="post" action="/eliminar">
              <input type="hidden" name="nombre" value="{seguro}">
              <button type="submit">Eliminar</button>
            </form>
          </td>
        </tr>""")
    cuerpo_filas = "\n".join(filas) if filas else "<tr><td colspan='3'>No hay archivos.</td></tr>"
    aviso_html = f"<p class='aviso'>{html.escape(aviso)}</p>" if aviso else ""
    pagina = f"""<!DOCTYPE html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <title>Origen y bordes</title>
  <style>
    body {{ font-family: sans-serif; margin: 2rem; max-width: 52rem; }}
    table {{ border-collapse: collapse; width: 100%; }}
    td, th {{ border: 1px solid #ccc; padding: 0.4rem; vertical-align: top; }}
    textarea {{ width: 100%; }}
    .aviso {{ background: #f4f4f4; padding: 0.6rem; }}
    .fresca {{ color: #1a7f37; }}
    .obsoleta {{ color: #b7791f; }}
    .invalidada {{ color: #b42318; }}
  </style>
</head>
<body>
  <h1>Origen</h1>
  <p>Archivos de <code>contenido/</code>. Agregar no avisa a los bordes.
  Modificar y eliminar sí: el borde que tenía copia deja de servirla.</p>
  {aviso_html}
  <h2>Agregar</h2>
  <form method="post" action="/agregar">
    <p><label>Nombre <input name="nombre" required></label></p>
    <p><textarea name="texto" rows="4" cols="48" placeholder="Texto del archivo"></textarea></p>
    <p><button type="submit">Agregar</button></p>
  </form>
  <h2>Archivos</h2>
  <table>
    <tr><th>Archivo</th><th>Versión</th><th></th></tr>
    {cuerpo_filas}
  </table>
  <h2>Caché de los bordes</h2>
  <p>Se lee al cargar la página; recarga para ver el cambio.</p>
  {_seccion_caches(estados)}
  {_seccion_cliente(list(estados), ultimo or {})}
</body>
</html>
"""
    return pagina.encode("utf-8")


class _Manejador(BaseHTTPRequestHandler):
    """Atiende la página del origen. No escribe logs/."""

    def do_GET(self) -> None:
        """Muestra la lista. Entra: la ruta. Sale: el HTML."""
        if urlparse(self.path).path != "/":
            self._responder(404, b"No esta")
            return
        self._mostrar()

    def _mostrar(self) -> None:
        """Arma la página completa: lista, cachés de los bordes y cliente."""
        archivos = ray.get(_origen.listar.remote())
        self._responder(200, _pagina(archivos, _aviso, caches(_bordes), _ultimo))

    def do_POST(self) -> None:
        """Agrega, modifica o elimina, y vuelve a la lista.

        Entra: el formulario. Sale: la página con una frase de lo que pasó.
        Si el otro nodo no contesta: lo dice la frase que devuelve la operación.
        """
        global _aviso, _ultimo
        ruta = urlparse(self.path).path
        largo = int(self.headers.get("Content-Length", "0"))
        if largo > _MAX_BYTES + 4096:
            self._responder(413, b"Demasiado grande")
            return
        campos = parse_qs(self.rfile.read(largo).decode("utf-8", errors="replace"))
        nombre = (campos.get("nombre") or [""])[0].strip()
        texto = (campos.get("texto") or [""])[0]
        if ruta == "/agregar":
            _aviso = agregar(_origen, nombre, texto)
        elif ruta == "/modificar":
            _aviso = modificar(_origen, nombre, texto)
        elif ruta == "/eliminar":
            _aviso = eliminar(_origen, nombre)
        elif ruta == "/pedir":
            borde = (campos.get("borde") or [""])[0]
            _ultimo = pedir(_clientes, borde, nombre)
        else:
            self._responder(404, b"No esta")
            return
        self._mostrar()

    def _responder(self, codigo: int, cuerpo: bytes) -> None:
        """Manda la respuesta HTTP. No anota historial."""
        self.send_response(codigo)
        self.send_header("Content-Type", "text/html; charset=utf-8")
        self.send_header("Content-Length", str(len(cuerpo)))
        self.end_headers()
        self.wfile.write(cuerpo)

    def log_message(self, formato: str, *args: Any) -> None:
        """No escribe el acceso HTTP en la consola: el historial es el de los nodos."""
        return


def arrancar():
    """Crea el origen y los dos bordes, y espera su listo.

    Entra: nada (lee la Config del entorno).
    Sale: el handle del origen, el dict de bordes y el dict de clientes
    (uno por borde, cada uno con ese borde primero en su orden).
    Si el otro nodo no contesta: el arranque falla al esperar listo.
    """
    cfg = Config.desde_entorno()
    ray.init(ignore_reinit_error=True)
    origen = Origen.remote()
    bordes = {nombre: Borde.remote(nombre, origen, cfg) for nombre in cfg.bordes}
    ray.get(origen.anotar_bordes.remote(bordes))
    ray.get(origen.listo.remote())
    ray.get([borde.listo.remote() for borde in bordes.values()])
    clientes = {}
    for nombre in cfg.bordes:
        orden = [nombre] + [b for b in cfg.bordes if b != nombre]
        clientes[nombre] = Cliente.remote("cliente", bordes,
                                          dataclasses.replace(cfg, bordes=orden))
    ray.get([c.listo.remote() for c in clientes.values()])
    return origen, bordes, clientes


def main() -> None:
    """Arranca el prototipo (origen, dos bordes, clientes) y sirve la página en localhost.

    Entra: nada. Sale: no vuelve hasta Ctrl+C; entonces apaga Ray.
    Si el otro nodo no contesta: el arranque falla antes de abrir la página.
    """
    global _origen, _bordes, _clientes
    _origen, _bordes, _clientes = arrancar()
    servidor = ThreadingHTTPServer(("127.0.0.1", _PUERTO), _Manejador)
    print(f"Página del origen: http://127.0.0.1:{_PUERTO}/", flush=True)
    try:
        servidor.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        servidor.server_close()
        ray.shutdown()


if __name__ == "__main__":
    main()
