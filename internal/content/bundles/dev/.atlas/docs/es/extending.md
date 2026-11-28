# Extender el arnés

> Este repositorio es **contenido** que aplica `atlasctl`. Extenderlo es añadir contenido, no ejecutar
> una segunda herramienta. Después de cada cambio, ejecuta `atlasctl apply` en un proyecto que consuma
> el bundle y `atlasctl check` para inspeccionar el resultado.

## Reglas base

- Trabaja en una rama y mantén el contenido determinista.
- Un marcador solo puede venir de `.atlas/PLACEHOLDERS.md`. No lo inventes.
- Lo desconocido es `TBD` o `N/A`, nunca una suposición plausible.
- El motor es dueño del estado, manifiesto, adaptadores y hooks. No los edites a mano.

## Añadir una skill

1. Crea `.agents/skills/<id>/SKILL.md` con frontmatter `name`, `description` y `license`.
2. Mantén el cuerpo portable: sin comandos específicos de host ni comandos de stack ocultos.
3. Ejecuta `atlasctl apply` y `atlasctl check`.

## Añadir un rol

1. Crea `.atlas/agents/<id>.md` con el cuerpo canónico del prompt, sin frontmatter de host.
2. Referencia `AGENTS.md` para comandos y arquitectura; no los dupliques.
3. El motor genera los adaptadores de host con `atlasctl apply`.
4. Ejecuta `atlasctl check`; `doctor` informa de la evidencia del host si está disponible.

## Añadir un host

El contenido aporta las plantillas en `.atlas/hosts/<id>/`. La estrategia y el registro de hosts viven
en el motor `atlasctl`, fuera de este payload. Añadir un host nuevo requiere un cambio en el motor; la
parte de contenido es el directorio de plantillas. El punto exacto de extensión del motor es TBD aquí.

## Añadir un perfil

1. Ejecuta `atlasctl profile detect` en el proyecto destino. Propone el perfil y, tras confirmar,
   escribe `.atlas/profiles/<id>.yaml` como dato del proyecto.
2. Sustituye los `TBD` por comandos y rutas reales. Si un comando no aplica, usa `N/A`.
3. Los campos y sus marcadores están en `.atlas/profiles/README.md` y `.atlas/PLACEHOLDERS.md`.
4. Ejecuta `atlasctl apply` y `atlasctl check`.

Un perfil es **dato**. No contiene procedimientos ni prompts. Se puede añadir un perfil sin cambiar el
motor; añadir un marcador de detección nuevo es un cambio del motor y queda TBD.

## Añadir un pack

Un pack es contenido procedimental opcional:

```text
.atlas/packs/<id>/
  pack.yaml
  README.md
  skills/<name>/SKILL.md
  agents/<role>.md
  docs/<template>.md
```

Los comandos y rutas van en el perfil, no en el pack. El motor aplica el contenido publicado; la
activación y el registro de packs en 0.6 son TBD. No inventes un comando de packs.

## Documentación

Las guías de usuario viven en `docs/harness/<idioma>/`. Las internas, en `.atlas/docs/<idioma>/`.
Mantén ambos idiomas sincronizados cuando exista el par.

## Verificación

Este repositorio no tiene gate Node. Las pruebas de garantía del motor en `atlasctl` validan el
contrato del contenido; en un proyecto, `atlasctl check` informa configuración pendiente y deriva, y
`atlasctl doctor` informa host, hooks y adaptador de specs.
