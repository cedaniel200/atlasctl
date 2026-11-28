# Estándar de calidad de prompt

> Aplica a todo archivo que sea **instrucción**: roles, skills, contexto del proyecto y packs. No
> aplica a documentación funcional ni técnica.

---

## Reglas

| Regla | Límite |
|---|---|
| Una responsabilidad por archivo | Si dice «y también», son dos archivos. |
| Extensión | Rol ≤ 120 líneas · skill ≤ 100 · contexto del proyecto ≤ 80 |
| No repetir el contrato | Se referencia (`AGENTS.md § Gates`), no se copia. |
| Accionable y verificable | Nada de «sé cuidadoso», «considera» o «hazlo bien». |
| Sin sintaxis de host | Nada de frontmatter: lo genera el motor. |
| Sin contradicciones con el contrato | Si las hay, se declara el conflicto. |
| Idioma | `language.agent` para prompts; `language.user` para documentación. |

---

## Cómo aplicar las reglas

### Una responsabilidad

Un rol que analiza e implementa son dos roles. Una skill que enseña y exige son dos skills. Divide
antes de añadir secciones; un archivo más largo no es un archivo mejor.

### Extensión

Cuenta el archivo completo, incluidos títulos y ejemplos. Si supera el tope, mueve procedimientos a una
skill o referencia el contrato. No comprimas la prosa hasta volverla ambigua.

### Contrato

`AGENTS.md` es la fuente operativa. Un prompt dice **dónde** vive una regla y **cuándo** aplicarla, no
lo que la regla dice. Un gate copiado deriva; una referencia no.

### Accionable

Cada regla nombra un disparador, una acción y un resultado. «Revisa el código con cuidado» no se puede
verificar; «rechaza un cambio sin una prueba que falle primero» sí.

### Sintaxis de host

El archivo canónico no lleva frontmatter YAML, ni `/comando`, ni `$comando`, ni campos propios de un
host. El motor añade el adaptador de cada host.

### Conflictos

Si una regla contradice `AGENTS.md`, detente y declara el conflicto en la propuesta. Nunca elijas un
lado en silencio.

### Idioma

Los prompts se escriben en `language.agent` (inglés por defecto). La documentación sigue
`language.user`.

---

## Lista de comprobación de aprobación

Responde **sí** a las siete antes de aprobar una propuesta:

1. ¿El archivo tiene una sola responsabilidad?
2. ¿Está dentro del tope de líneas de su tipo?
3. ¿Referencia el contrato en vez de copiarlo?
4. ¿Cada regla es accionable y verificable?
5. ¿Está libre de sintaxis de host y frontmatter?
6. ¿Todo conflicto con el contrato está declarado?
7. ¿El idioma es el correcto para su tipo?

Un **no** es una solicitud de cambio, no un comentario.

---

## Conflictos conocidos

- Las skills existentes todavía empiezan con frontmatter YAML; el motor aún no genera el frontmatter
  de las skills. El contenido nuevo sigue este estándar y el chequeo de garantías mantiene los
  archivos actuales como línea base conocida.
- `.atlas/packs/_templates/pack/skills/README.md` todavía pide frontmatter. Es un conflicto conocido
  hasta que el motor lo genere.
- Varios roles y skills existentes superan los topes de líneas. El chequeo de garantías los reporta;
  su tamaño no es un precedente.
