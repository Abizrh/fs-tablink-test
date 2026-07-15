# Frontend: React / TailwindCSS

Clean Architecture layers, dependency rule points inward:

```
presentation (pages, components, hooks)  →  usecases  →  domain  ←  infrastructure (api)
```

```
src/
  domain/
    entities/         Ingredient, Item, PagedResult (plain types)
    repositories/      IngredientRepository / ItemRepository interfaces (ports)
  usecases/            business rules + client-side validation, depend on the interfaces only
  infrastructure/api/  fetch-based adapters implementing the repository interfaces
  presentation/
    pages/             IngredientPage, ItemPage
    components/        DataTable, Pagination, IngredientForm, ItemForm
    hooks/             useIngredients, useItems: wire a page component to a usecase
```

`presentation` never imports `infrastructure` directly except at the hook's
composition point (`new IngredientApiRepository()` / `new ItemApiRepository()`),
which is where you'd swap in a different implementation (e.g. a mock for tests).

## Run

```bash
cp .env.example .env
npm install
npm run dev
```

Requires the backend running on `http://localhost:3000` (see `../backend/README.md`).
