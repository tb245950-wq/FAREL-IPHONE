# Authorization matrix

**Status:** PROPOSED; **requirement:** TRACEABILITY_PENDING. **Tujuan/scope:** actor versus operasi tenant dan object. **Sumber:** overview, SECURITY_DATA_DESIGN dan verification policy. **Asumsi:** permission aktual memerlukan membership aktif dan objek dalam tenant; system identities scoped, bukan membership manusia otomatis. **Open decisions:** delegation, separation of duties, role assignment dan administrative recovery. **Acceptance:** uji deny-by-default, role, object, IDOR dan audit sebelum rilis.

| Operasi | Administrator | Security Analyst | Developer | Worker | ML service |
|---|---|---|---|---|---|
| membership/roles | kelola dalam tenant bila punya grant | tidak default | tidak | tidak | tidak |
| target/scope dan assessment | role scope jika secara eksplisit granted | create/review bila diberi izin; target harus authorized | view jika granted | hanya job yang authorized dan dibatasi | tidak |
| finding/risk | view jika granted | view/edit context dalam scope | view assigned atau granted | hasil assessment melalui API/job terotorisasi | hanya input fitur minimum |
| assign remediation | bila ada explicit permission | assign ke member tenant aktif | tidak | tidak | tidak |
| remediation updates/evidence | view dengan explicit permission | review dengan permission | write/view task assigned; attachment private | tidak default | tidak |
| priority / override | hanya dengan analyst permission | accept/override/manual dengan alasan | view jika granted | tidak | rekomendasi saja |
| verification/closure/reopen | hanya dengan analyst permission | keputusan berdasarkan evidence/coverage | submit evidence, tidak close | hasil teknis, bukan keputusan | tidak |
| audit | terbatas dan audited | jika punya audit permission | tidak default | hanya emit event minimum | tidak |

Setiap request: auth → membership aktif tenant server-derived → permission dan object-level check → transaksi + audit, reject tanpa bocor existence. Grant default minimal; admin bukan superuser lintas tenant. Worker mendapat service identity, job id tenant/scope, waktu dan bounded egress; tidak dapat memilih target sendiri. ML dipanggil API melalui service authentication dan tidak mendapat DB/Redis, credentials user, akses objek evidence, atau write ke finding. Database constraints dan RLS adalah defense in depth, bukan pengganti authorization. Worker/admin privileged path, denial logging, audit akses evidence dan revoked session perlu diuji.
