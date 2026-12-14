# Offline Draft 2020-12 meta-schemas

The eight JSON files in `draft2020-12/` are copied without changes from
`github.com/google/jsonschema-go@v0.4.3/jsonschema/meta-schemas/draft2020-12/`.
They are trusted embedded compiler assets. User schemas never receive the loader
used to initialize these assets, and compilation never fetches schemas at runtime.

Source: https://github.com/google/jsonschema-go/tree/v0.4.3/jsonschema/meta-schemas/draft2020-12

Pinned module checksum: `h1:/DBOLZTfDow7pe2GmaJNhltueGTtDKICi8V8p+DQPd0=`.

The provider module's MIT notice is retained in `LICENSE.google-jsonschema-go`.
The original JSON Schema specification repository offers BSD-3-Clause or AFL-3.0;
the BSD-3-Clause notice is retained in `LICENSE.json-schema`.
The exact original specification commit used by the provider module is not
recorded by that module, so no such commit identity is asserted here.

License sources inspected on 2026-12-10:

- https://github.com/google/jsonschema-go/blob/v0.4.3/LICENSE
- https://github.com/json-schema-org/json-schema-spec/blob/main/README.md#license
- https://github.com/json-schema-org/json-schema-spec/blob/main/LICENSE

| File | SHA-256 |
| --- | --- |
| `schema.json` | `41da76f5afb7ce062d248f762463a92f7ca47e4e0f905b224ba6afeef91ded0f` |
| `meta/core.json` | `21f79d143fab1f180245c331e5657057045b36794d41fe151e6e4fed65035299` |
| `meta/applicator.json` | `bf273b26f9f735b93ece78f2b61b36676e1d122ce78ab37ad5a2e45dfa1ca2b1` |
| `meta/unevaluated.json` | `fc99f32188da41689a9382af174dd42e8b255e4374965c157b8286556b4ab2bc` |
| `meta/validation.json` | `e921c5b79264d3689af01c1af1ffdf692e09f1c45df90a0f08eb7288c9acdeab` |
| `meta/meta-data.json` | `c664d438a84d58889c8edecd248ce2f945a4bc0e3b087323b11303dc136abfbe` |
| `meta/format-annotation.json` | `5c79404f831dd905c0f40fefac7c6f3e51bf3729b4a876a5c2020178d97f3bcc` |
| `meta/content.json` | `a10456605b2b5bb12a1b4dcfc0300f02f54d3e8bb3646bed7724583866627682` |
