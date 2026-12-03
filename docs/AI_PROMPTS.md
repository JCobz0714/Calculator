# AI prompt log

This log preserves the original user prompts available in the Codex conversation. Append earlier planning prompts from their original conversation or export when available.

## Codex — Review the planning documents

```text
Necesito que leas completamente los archivos SPEC.md, DESIGN.md, AGENTS.md y MEMORY.md ubicados en la carpeta raíz del proyecto.

Analiza los requerimientos, el diseño técnico y las instrucciones de desarrollo. Identifica si existen contradicciones o ambigüedades importantes entre los documentos.

Si todo es coherente, plantea un plan de implementación sencillo, dividido en etapas, respetando las decisiones técnicas establecidas y evitando la sobreingeniería.

Todavia no escribas nada de codigo. Primero presenta el plan de implementación para que pueda revisarlo y aprobarlo.
```

## Codex — Prepare the project

```text
listo, entonces empecemos por la primera parte de la implementacion que es preparar el proyecto alineando las rutas y registrando las decisiones aprobadas, inicializar backend/ con Go y frontend/ con React, typescript y vite, crear tambien el .gitignore y abrir el registro de prompts con los originales disponibles
```

## Codex — Implement and test the calculator package

```text
empecemos ahora con la implementacion de la segunda parte: Crear las siete funciones independientes, el registro privado y los errores centinela. Probar a través de Calculate la cantidad de operandos, los valores finitos, las restricciones de dominio y el desbordamiento. Verificar también los casos válidos fáciles de rechazar por error, como (-2)^3, el resultado cero y los porcentajes negativos
```

## Codex — Connect and test the HTTP endpoint

```text
empecemos ahora con la implementacion de la tercera parte: Conectar el único endpoint al núcleo. Distinguir, por ejemplo, operands: null (MISSING_REQUIRED_FIELD) de operands: [null, 2] (INVALID_OPERAND). Verificar con httptest los estados, los códigos y el resultado numérico para los casos AC-01 a AC-19.
```

## Codex — Implement and test the calculator frontend

```text
empecemos ahora con la implementacion de la cuarta parte: Crear los componentes previstos y calculatorApi.ts. Conservar las entradas como texto hasta validarlas, enviar un solo operando para raíz y etiquetar claramente porcentaje y potencia. Con Vitest y React Testing Library, comprobar la petición enviada, la expresión mostrada, la carga, los envíos duplicados y los fallos de API o red
```

## Codex — Verify the application and complete the documentation

```text
empecemos ahora con la implementacion de la quinta y ultima parte: Ejecutar ambos servicios, probar las siete operaciones, simular una API caída y revisar la interfaz en móvil. Ejecutar formato, go vet, pruebas de ambas capas y npm run build. Documentar en docs/COVERAGE.md la cobertura medida y cómo reproducirla. Completar el README, el registro de prompts y la memoria. Docker queda como mejora opcional después de verificar los entregables obligatorios
```
