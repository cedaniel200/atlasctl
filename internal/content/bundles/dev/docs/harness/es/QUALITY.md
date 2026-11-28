# QUALITY — gates, métricas y CRAP

> Los controles de calidad son **señales**, no objetivos. Nunca manipules métricas para pasar un gate.

## Dónde viven los comandos

Las herramientas y comandos reales del proyecto son **datos**:

- `atlasctl create` pregunta identidad y configuración.
- `atlasctl profile detect` propone un esqueleto de perfil con `commands`; añade `quality`/`qa` cuando el proyecto los necesite.
- `atlasctl configure` puede actualizar la configuración del proyecto.
- El motor resuelve los valores del perfil en `AGENTS.md` § Comandos.
- `atlasctl check` informa del estado del proyecto; no sustituye a las herramientas de calidad.

Si un comando es desconocido, el perfil usa `TBD`/`N/A`; nunca lo inventes.

## Menú por stack

| Categoría | Java/Kotlin | TypeScript/JS | Python | Go |
|---|---|---|---|---|
| Estilo | Checkstyle / ktlint | ESLint + Prettier | ruff | gofmt |
| Análisis estático | SpotBugs / ErrorProne / Detekt | `tsc --noEmit` | mypy | `go vet`, staticcheck |
| Arquitectura | ArchUnit | dependency-cruiser | import-linter | — |
| Complejidad / riesgo | **CRAP** | **CRAP** | **CRAP** | **CRAP** |
| Cobertura | JaCoCo | c8 / Vitest | pytest-cov | `go test -cover` |
| Mutación | PIT | Stryker | mutmut | go-mutesting |
| Secretos | gitleaks | gitleaks | gitleaks | gitleaks |

Son ejemplos; el perfil declara lo que el proyecto ejecuta de verdad.

## CRAP

`CRAP(m) = complejidad(m)² × (1 − cobertura(m))³ + complejidad(m)`

Combina complejidad ciclomática y cobertura: un método complejo **y** sin pruebas puntúa alto.

### Umbral 6

Con umbral **6**:

| Complejidad | Cobertura mínima |
|---:|---:|
| 1 | 0% |
| 2 | 0% (CRAP = 6 exacto) |
| 3 | 30.7% |
| 4 | 50% |
| 5 | 65.8% |
| 6 | **100%** |
| ≥ 7 | **imposible** |

### Cómo se aplica

| Regla | Por qué |
|---|---|
| **Gate incremental**: solo archivos tocados por el cambio | No bloquea un proyecto legacy |
| **Ratchet** en brownfield: falla si empeora respecto a la línea base | Mejora continua sin reescribir todo |
| Exclusiones declaradas: código generado, DTOs, configuración, migraciones, `main` | Evita ruido sin ocultar lógica |
| Informe **p50 / p90 / peor método** | Un solo pass/fail oculta la distribución |

### Configuración

- Umbral: `AGENTS.md` § Preferencias (`CRAP_THRESHOLD`, por defecto `6`).
- Comando: `AGENTS.md` § Comandos (`CRAP_COMMAND`), tomado del perfil.
- Cambiarlo es una decisión del proyecto, no un ajuste silencioso.

## Gates del cambio

| Gate | Criterio |
|---|---|
| Lint | **0 violaciones** en archivos tocados (las preexistentes se corrigen). |
| CRAP | ≤ umbral por método, en archivos tocados. |
| Cobertura | Los caminos nuevos tienen cobertura razonable; sin ramas críticas descubiertas. |
| Mutación | Opcional; puntuación muy baja en clases tocadas → hallazgo medio. |
| Secretos | gitleaks sin hallazgos. |
| Comentarios | Referencian ADRs o documentación funcional, nunca specs. |

## Ejemplos de comandos

**Java + Gradle**

```bash
./gradlew checkstyleMain checkstyleTest spotbugsMain test
./gradlew crapAnalysis
./gradlew jacocoTestReport
./gradlew pitest
```

**Node + TypeScript**

```bash
pnpm lint && pnpm typecheck && pnpm test
# Ejecuta el comando CRAP del proyecto; si no está configurado, es TBD.
pnpm test -- --coverage
npx stryker run
```

> Los comandos reales están en `AGENTS.md` y en el perfil. Si no existen, se marcan `TBD` y nunca se
> inventan.

## Qué no hacer

- Borrar líneas en blanco, partir métodos sin cohesión o añadir pruebas triviales para bajar una métrica.
- Subir el umbral de CRAP para que pase un cambio.
- Excluir archivos con lógica real.
- Ignorar un hallazgo de QA o revisión sin documentarlo y consultarlo.
