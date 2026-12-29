# Glosario

> Términos usados en la documentación del arnés.

| Término | Qué es |
|---|---|
| **Arnés** | El contenido y el motor que guían al agente: contrato, skills, roles, perfiles, hosts y comprobaciones. |
| **Bundle de contenido** | El payload que aplica `atlasctl`; este repositorio. |
| **Motor** | El binario `atlasctl` que resuelve el setup, aplica contenido, comprueba y diagnostica. |
| **Core** | Contenido compartido: `AGENTS.md`, roles, hosts, docs, packs, perfiles, placeholders y skills. |
| **Host** | OpenCode, Claude Code, Cursor o Codex. |
| **Adaptador** | Archivos específicos de host generados desde los roles canónicos y las plantillas de host. |
| **Skill** | Procedimiento reutilizable que el agente carga cuando la tarea coincide con su descripción. |
| **Rol / agente** | `analyst`, `engineer`, `reviewer`, `qa-analyst`, `doc-writer`; opcionales: `mentor`, `business-strategist`. |
| **Pack** | Conocimiento procedimental opcional. |
| **Perfil** | Datos de stack: comandos, rutas, calidad y QA. |
| **Placeholder** | Marcador cerrado `{{NAME}}` que se resuelve desde el estado o el perfil antes de aplicar contenido. |
| **Base / overrides / generated / owned** | Capas de actualización: reemplazada por el motor, del adoptante sobre una ruta base, regenerada o solo del adoptante. |
| **Estado / manifiesto** | Datos del motor: respuestas del proyecto e inventario de archivos aplicados con hashes y capas. |
| **Gate** | Condición bloqueante: artefacto aprobado, QA, PR, archive/merge. |
