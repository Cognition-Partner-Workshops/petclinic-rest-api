| # | Case | Request | Java (PostgreSQL) | Go (PostgreSQL) | Result | Differs in |
|---|---|---|---|---|---|---|
| 1 | `owners.list` | `GET /api/owners` | 200 [10] | 200 [10] | MATCH |  |
| 2 | `owners.list.byLastName` | `GET /api/owners?lastName=Davis` | 200 [2] | 200 [2] | MATCH |  |
| 3 | `owners.list.byLastNamePrefix` | `GET /api/owners?lastName=Da` | 200 [2] | 200 [2] | MATCH |  |
| 4 | `owners.list.byLastName.none` | `GET /api/owners?lastName=zzz` | 404 | 404 | MATCH |  |
| 5 | `owners.get` | `GET /api/owners/1` | 200 body | 200 body | MATCH |  |
| 6 | `owners.get.multiPets` | `GET /api/owners/3` | 200 body | 200 body | MATCH |  |
| 7 | `owners.get.404` | `GET /api/owners/999` | 404 | 404 | MATCH |  |
| 8 | `owners.get.badId` | `GET /api/owners/abc` | 500 problem:MethodArgumentTypeMismatchException | 500 problem:MethodArgumentTypeMismatchException | MATCH |  |
| 9 | `owners.pet.get` | `GET /api/owners/6/pets/7` | 200 body | 200 body | MATCH |  |
| 10 | `owners.pet.get.notOwned` | `GET /api/owners/1/pets/2` | 404 | 404 | MATCH |  |
| 11 | `owners.pet.get.ownerMissing` | `GET /api/owners/999/pets/1` | 404 | 404 | MATCH |  |
| 12 | `pets.list` | `GET /api/pets` | 200 [13] | 200 [13] | MATCH |  |
| 13 | `pets.get` | `GET /api/pets/7` | 200 body | 200 body | MATCH |  |
| 14 | `pets.get.404` | `GET /api/pets/999` | 404 | 404 | MATCH |  |
| 15 | `visits.list` | `GET /api/visits` | 200 [4] | 200 [4] | MATCH |  |
| 16 | `visits.get` | `GET /api/visits/1` | 200 body | 200 body | MATCH |  |
| 17 | `visits.get.404` | `GET /api/visits/999` | 404 | 404 | MATCH |  |
| 18 | `vets.list` | `GET /api/vets` | 200 [6] | 200 [6] | MATCH |  |
| 19 | `vets.get` | `GET /api/vets/3` | 200 body | 200 body | MATCH |  |
| 20 | `vets.get.404` | `GET /api/vets/999` | 404 | 404 | MATCH |  |
| 21 | `specialties.list` | `GET /api/specialties` | 200 [3] | 200 [3] | MATCH |  |
| 22 | `specialties.get` | `GET /api/specialties/1` | 200 body | 200 body | MATCH |  |
| 23 | `specialties.get.404` | `GET /api/specialties/999` | 404 | 404 | MATCH |  |
| 24 | `pettypes.list` | `GET /api/pettypes` | 200 [6] | 200 [6] | MATCH |  |
| 25 | `pettypes.get` | `GET /api/pettypes/1` | 200 body | 200 body | MATCH |  |
| 26 | `pettypes.get.404` | `GET /api/pettypes/999` | 404 | 404 | MATCH |  |
| 27 | `owners.list.emptyLastName` | `GET /api/owners?lastName=` | 200 [10] | 200 [10] | MATCH |  |
| 28 | `cors.simple` | `GET /api/pettypes/1` | 200 body | 200 body | MATCH |  |
| 29 | `cors.preflight` | `OPTIONS /api/owners` | 200 | 200 | MATCH |  |
| 30 | `cors.preflight.headers` | `OPTIONS /api/pettypes` | 200 | 200 | MATCH |  |
| 31 | `cors.preflight.badId` | `OPTIONS /api/owners/abc` | 200 | 200 | MATCH |  |
| 32 | `cors.preflight.methodNotMapped` | `OPTIONS /api/owners` | 200 | 200 | MATCH |  |
| 33 | `cors.preflight.unknownRoute` | `OPTIONS /api/nope` | 200 | 200 | MATCH |  |
| 34 | `cors.preflight.actuator` | `OPTIONS /actuator/health` | 200 | 200 | MATCH |  |
| 35 | `method.notAllowed` | `PATCH /api/owners/1` | 500 problem:HttpRequestMethodNotSupportedException | 500 problem:HttpRequestMethodNotSupportedException | MATCH |  |
| 36 | `failing.oops` | `GET /api/oops` | 500 problem:NoResourceFoundException | 500 problem:NoResourceFoundException | MATCH |  |
| 37 | `unknown.route` | `GET /api/nope` | 500 problem:NoResourceFoundException | 500 problem:NoResourceFoundException | MATCH |  |
| 38 | `owners.add` | `POST /api/owners` | 201 body | 201 body | MATCH |  |
| 39 | `owners.add.invalid` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 40 | `owners.add.missing` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 41 | `owners.add.tooLong` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 42 | `owners.add.malformed` | `POST /api/owners` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 43 | `owners.add.empty` | `POST /api/owners` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 44 | `owners.add.wrongMediaType` | `POST /api/owners` | 500 problem:HttpMediaTypeNotSupportedException | 500 problem:HttpMediaTypeNotSupportedException | MATCH |  |
| 45 | `owners.add.numericTelephone` | `POST /api/owners` | 201 body | 201 body | MATCH |  |
| 46 | `owners.add.numericName` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 47 | `owners.add.shortTelephone` | `POST /api/owners` | 500 problem:ConstraintViolationException | 500 problem:ConstraintViolationException | MATCH |  |
| 48 | `owners.add.extraId` | `POST /api/owners` | 201 body | 201 body | MATCH |  |
| 49 | `owners.update` | `PUT /api/owners/11` | 204 | 204 | MATCH |  |
| 50 | `owners.update.404` | `PUT /api/owners/999` | 404 | 404 | MATCH |  |
| 51 | `owners.update.invalid` | `PUT /api/owners/11` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 52 | `owners.update.shortTelephone` | `PUT /api/owners/11` | 500 problem:TransactionSystemException | 500 problem:TransactionSystemException | MATCH |  |
| 53 | `owners.get.afterUpdate` | `GET /api/owners/11` | 200 body | 200 body | MATCH |  |
| 54 | `owners.pet.add` | `POST /api/owners/11/pets` | 201 body | 201 body | MATCH |  |
| 55 | `owners.pet.add.ownerMissing` | `POST /api/owners/999/pets` | 404 | 404 | MATCH |  |
| 56 | `owners.pet.add.future` | `POST /api/owners/11/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 57 | `owners.pet.add.tooOld` | `POST /api/owners/11/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 58 | `owners.pet.add.missingType` | `POST /api/owners/11/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 59 | `owners.pet.add.badDate` | `POST /api/owners/11/pets` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 60 | `owners.pet.add.unknownType` | `POST /api/owners/11/pets` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 61 | `owners.pet.add.typeNoName` | `POST /api/owners/11/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 62 | `owners.pet.add.typeNameMismatch` | `POST /api/owners/11/pets` | 201 body | 201 body | MATCH |  |
| 63 | `owners.pet.add.longName` | `POST /api/owners/11/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 64 | `owners.pet.add.emptyName` | `POST /api/owners/11/pets` | 500 problem:ConstraintViolationException | 500 problem:ConstraintViolationException | MATCH |  |
| 65 | `owners.pet.add.typeIdAsString` | `POST /api/owners/11/pets` | 201 body | 201 body | MATCH |  |
| 66 | `owners.pet.update` | `PUT /api/owners/11/pets/14` | 204 | 204 | MATCH |  |
| 67 | `owners.pet.update.petMissing` | `PUT /api/owners/11/pets/999` | 404 | 404 | MATCH |  |
| 68 | `owners.pet.update.ownerMissing` | `PUT /api/owners/999/pets/14` | 404 | 404 | MATCH |  |
| 69 | `owners.pet.update.invalid` | `PUT /api/owners/11/pets/14` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 70 | `owners.pet.update.emptyName` | `PUT /api/owners/11/pets/14` | 500 problem:TransactionSystemException | 500 problem:TransactionSystemException | MATCH |  |
| 71 | `owners.pet.get.new` | `GET /api/owners/11/pets/14` | 200 body | 200 body | MATCH |  |
| 72 | `owners.visit.add` | `POST /api/owners/11/pets/14/visits` | 201 body | 201 body | MATCH |  |
| 73 | `owners.visit.add.later` | `POST /api/owners/11/pets/14/visits` | 201 body | 201 body | MATCH |  |
| 74 | `owners.visit.add.petMissing` | `POST /api/owners/11/pets/999/visits` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 75 | `owners.visit.add.noDate` | `POST /api/owners/11/pets/14/visits` | 201 body | 201 body | MATCH |  |
| 76 | `owners.visit.add.invalid` | `POST /api/owners/11/pets/14/visits` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 77 | `visits.add` | `POST /api/visits` | 201 body | 201 body | MATCH |  |
| 78 | `visits.add.missingPetId` | `POST /api/visits` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 79 | `visits.add.petMissing` | `POST /api/visits` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 80 | `visits.add.invalid` | `POST /api/visits` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 81 | `visits.update` | `PUT /api/visits/5` | 204 | 204 | MATCH |  |
| 82 | `visits.update.404` | `PUT /api/visits/999` | 404 | 404 | MATCH |  |
| 83 | `visits.update.invalid` | `PUT /api/visits/5` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 84 | `visits.get.afterUpdate` | `GET /api/visits/5` | 200 body | 200 body | MATCH |  |
| 85 | `pets.get.withVisits` | `GET /api/pets/14` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 86 | `pets.update` | `PUT /api/pets/14` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 87 | `pets.update.minimal` | `PUT /api/pets/14` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 88 | `pets.update.404` | `PUT /api/pets/999` | 404 | 404 | MATCH |  |
| 89 | `pets.update.invalid` | `PUT /api/pets/14` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 90 | `pets.update.emptyName` | `PUT /api/pets/14` | 500 problem:TransactionSystemException | 500 problem:TransactionSystemException | MATCH |  |
| 91 | `pets.get.afterUpdate` | `GET /api/pets/14` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 92 | `visits.delete` | `DELETE /api/visits/7` | 404 | 404 | MATCH |  |
| 93 | `visits.delete.404` | `DELETE /api/visits/999` | 404 | 404 | MATCH |  |
| 94 | `visits.list.afterWrites` | `GET /api/visits` | 200 [8] | 200 [8] | MATCH |  |
| 95 | `pettypes.add` | `POST /api/pettypes` | 201 body | 201 body | MATCH |  |
| 96 | `pettypes.add.invalid` | `POST /api/pettypes` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 97 | `pettypes.update` | `PUT /api/pettypes/7` | 204 | 204 | MATCH |  |
| 98 | `pettypes.update.noId` | `PUT /api/pettypes/7` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 99 | `pettypes.update.404` | `PUT /api/pettypes/999` | 404 | 404 | MATCH |  |
| 100 | `pettypes.update.invalid` | `PUT /api/pettypes/7` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 101 | `pettypes.list.afterWrites` | `GET /api/pettypes` | 200 [7] | 200 [7] | MATCH |  |
| 102 | `pettypes.delete` | `DELETE /api/pettypes/7` | 204 | 204 | MATCH |  |
| 103 | `pettypes.delete.404` | `DELETE /api/pettypes/999` | 404 | 404 | MATCH |  |
| 104 | `specialties.add` | `POST /api/specialties` | 201 body | 201 body | MATCH |  |
| 105 | `specialties.add.invalid` | `POST /api/specialties` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 106 | `specialties.update` | `PUT /api/specialties/4` | 204 | 204 | MATCH |  |
| 107 | `specialties.update.404` | `PUT /api/specialties/999` | 404 | 404 | MATCH |  |
| 108 | `specialties.update.invalid` | `PUT /api/specialties/4` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 109 | `specialties.get.afterUpdate` | `GET /api/specialties/4` | 200 body | 200 body | MATCH |  |
| 110 | `vets.add` | `POST /api/vets` | 201 body | 201 body | MATCH |  |
| 111 | `vets.add.noSpecialties` | `POST /api/vets` | 201 body | 201 body | MATCH |  |
| 112 | `vets.add.unknownSpecialty` | `POST /api/vets` | 201 body | 201 body | MATCH |  |
| 113 | `vets.add.invalid` | `POST /api/vets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 114 | `vets.update` | `PUT /api/vets/7` | 204 | 204 | MATCH |  |
| 115 | `vets.update.404` | `PUT /api/vets/999` | 404 | 404 | MATCH |  |
| 116 | `vets.update.invalid` | `PUT /api/vets/7` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 117 | `vets.get.afterUpdate` | `GET /api/vets/7` | 200 body | 200 body | MATCH |  |
| 118 | `specialties.delete.inUse` | `DELETE /api/specialties/1` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 119 | `vets.get.afterSpecialtyDelete` | `GET /api/vets/2` | 200 body | 200 body | MATCH |  |
| 120 | `specialties.delete.404` | `DELETE /api/specialties/999` | 404 | 404 | MATCH |  |
| 121 | `vets.delete` | `DELETE /api/vets/7` | 204 | 204 | MATCH |  |
| 122 | `vets.delete.404` | `DELETE /api/vets/999` | 404 | 404 | MATCH |  |
| 123 | `vets.list.afterWrites` | `GET /api/vets` | 200 [8] | 200 [8] | MATCH |  |
| 124 | `pets.delete` | `DELETE /api/pets/14` | 204 | 204 | MATCH |  |
| 125 | `pets.get.afterDelete` | `GET /api/pets/14` | 404 | 404 | MATCH |  |
| 126 | `pets.delete.404` | `DELETE /api/pets/999` | 404 | 404 | MATCH |  |
| 127 | `owners.delete` | `DELETE /api/owners/11` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 128 | `owners.delete.withPets` | `DELETE /api/owners/6` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 129 | `visits.get.cascadeDeleted` | `GET /api/visits/1` | 200 body | 200 body | MATCH |  |
| 130 | `owners.delete.404` | `DELETE /api/owners/999` | 404 | 404 | MATCH |  |
| 131 | `pettypes.delete.inUse` | `DELETE /api/pettypes/4` | 204 | 204 | MATCH |  |
| 132 | `pets.get.cascadeDeletedByType` | `GET /api/pets/6` | 404 | 404 | MATCH |  |
| 133 | `owners.delete.exclusiveType` | `DELETE /api/owners/2` | 204 | 204 | MATCH |  |
| 134 | `pettypes.get.afterOwnerDelete` | `GET /api/pettypes/6` | 404 | 404 | MATCH |  |
| 135 | `owners.delete.sharedType` | `DELETE /api/owners/1` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 136 | `pets.get.sameTypeOtherOwner` | `GET /api/pets/13` | 200 body | 200 body | MATCH |  |
| 137 | `owners.list.afterDeletes` | `GET /api/owners` | 200 [12] | 200 [12] | MATCH |  |
| 138 | `users.add` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 139 | `users.add.prefixedRole` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 140 | `users.add.duplicate` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 141 | `users.add.noEnabled` | `POST /api/users` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 142 | `users.add.emptyRoleName` | `POST /api/users` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 143 | `users.add.noRoles` | `POST /api/users` | 500 problem:IllegalArgumentException | 500 problem:IllegalArgumentException | MATCH |  |
| 144 | `users.add.missingUsername` | `POST /api/users` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 145 | `auth.none` | `GET /api/vets` | 401 | 401 | MATCH |  |
| 146 | `auth.wrongPassword` | `GET /api/vets` | 401 | 401 | MATCH |  |
| 147 | `auth.admin.vets` | `GET /api/vets` | 200 [8] | 200 [8] | MATCH |  |
| 148 | `auth.admin.owners` | `GET /api/owners/1` | 200 body | 200 body | MATCH |  |
| 149 | `auth.admin.createOwnerOnlyUser` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 150 | `auth.ownerAdmin.owners` | `GET /api/owners/1` | 200 body | 200 body | MATCH |  |
| 151 | `auth.ownerAdmin.pettypes` | `GET /api/pettypes` | 200 [4] | 200 [4] | MATCH |  |
| 152 | `auth.ownerAdmin.vets.forbidden` | `GET /api/vets` | 500 problem:AuthorizationDeniedException | 500 problem:AuthorizationDeniedException | MATCH |  |
| 153 | `auth.ownerAdmin.addPetType.forbidden` | `POST /api/pettypes` | 500 problem:AuthorizationDeniedException | 500 problem:AuthorizationDeniedException | MATCH |  |
| 154 | `auth.ownerAdmin.addUser.forbidden` | `POST /api/users` | 500 problem:AuthorizationDeniedException | 500 problem:AuthorizationDeniedException | MATCH |  |
| 155 | `auth.admin.createDisabledUser` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 156 | `auth.disabledUser` | `GET /api/vets` | 401 | 401 | MATCH |  |
| 157 | `auth.admin.createPlainPasswordUser` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 158 | `auth.plainPasswordUser` | `GET /api/vets` | 401 | 401 | MATCH |  |
| 159 | `auth.none.unknownRoute` | `GET /api/nope` | 401 | 401 | MATCH |  |
| 160 | `auth.none.health` | `GET /actuator/health` | 401 | 401 | MATCH |  |
| 161 | `auth.badBase64` | `GET /api/vets` | 401 | 401 | MATCH |  |
| 162 | `auth.lowercaseScheme` | `GET /api/vets` | 200 [8] | 200 [8] | MATCH |  |
| 163 | `auth.ownerAdmin.invalidBodyOnVetEndpoint` | `POST /api/vets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 164 | `auth.ownerAdmin.badIdOnVetEndpoint` | `GET /api/vets/abc` | 500 problem:MethodArgumentTypeMismatchException | 500 problem:MethodArgumentTypeMismatchException | MATCH |  |
| 165 | `auth.ownerAdmin.negativeIdOnVetEndpoint` | `GET /api/vets/-1` | 500 problem:AuthorizationDeniedException | 500 problem:AuthorizationDeniedException | MATCH |  |
| 166 | `health` | `GET /actuator/health` | 200 body | 200 body | MATCH |  |
| 167 | `health.noAccept` | `GET /actuator/health` | 200 body | 200 body | MATCH |  |
| 168 | `health.liveness` | `GET /actuator/health/liveness` | 200 body | 200 body | MATCH |  |
| 169 | `health.unknownGroup` | `GET /actuator/health/nope` | 404 | 404 | MATCH |  |
| 170 | `head.request` | `HEAD /api/pettypes` | 200 | 200 | MATCH |  |
| 171 | `options.plain` | `OPTIONS /api/pettypes` | 200 | 200 | MATCH |  |
| 172 | `owners.get.negativeId` | `GET /api/owners/-1` | 500 problem:ConstraintViolationException | 500 problem:ConstraintViolationException | MATCH |  |
| 173 | `owners.get.overflowId` | `GET /api/owners/99999999999` | 500 problem:MethodArgumentTypeMismatchException | 500 problem:MethodArgumentTypeMismatchException | MATCH |  |
| 174 | `owners.get.plusSign` | `GET /api/owners/+3` | 200 body | 200 body | MATCH |  |
| 175 | `owners.add.trailingGarbage` | `POST /api/owners` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 176 | `owners.add.nullBody` | `POST /api/owners` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 177 | `owners.add.arrayBody` | `POST /api/owners` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 178 | `owners.add.objectTelephone` | `POST /api/owners` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 179 | `owners.add.booleanTelephone` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 180 | `owners.add.floatTelephone` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 181 | `owners.add.uppercaseKey` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 182 | `owners.add.noContentType` | `POST /api/owners` | 500 problem:HttpMediaTypeNotSupportedException | 500 problem:HttpMediaTypeNotSupportedException | MATCH |  |
| 183 | `owners.add.charset` | `POST /api/owners` | 201 body | 201 body | MATCH |  |
| 184 | `owners.add.unicodeName` | `POST /api/owners` | 201 body | 201 body | MATCH |  |
| 185 | `owners.pet.add.dateTime` | `POST /api/owners/3/pets` | 201 body | 201 body | MATCH |  |
| 186 | `owners.pet.add.dateArray` | `POST /api/owners/3/pets` | 201 body | 201 body | MATCH |  |
| 187 | `owners.pet.add.emptyDate` | `POST /api/owners/3/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 188 | `owners.pet.add.floatTypeId` | `POST /api/owners/3/pets` | 201 body | 201 body | MATCH |  |
| 189 | `owners.pet.add.emptyTypeId` | `POST /api/owners/3/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 190 | `owners.pet.add.negativeTypeId` | `POST /api/owners/3/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 191 | `owners.pet.add.typeAsString` | `POST /api/owners/3/pets` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 192 | `pets.update.invalidVisits` | `PUT /api/pets/3` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 193 | `pettypes.update.negativeId` | `PUT /api/pettypes/2` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 194 | `visits.add.negativePetId` | `POST /api/visits` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 195 | `visits.add.negativeId` | `POST /api/visits` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 196 | `visits.add.existingId` | `POST /api/visits` | 201 body | 201 body | MATCH |  |
| 197 | `visits.get.afterMerge` | `GET /api/visits/1` | 200 body | 200 body | MATCH |  |
| 198 | `visits.add.existingIdMissingPet` | `POST /api/visits` | 500 problem:ObjectRetrievalFailureException | 500 problem:ObjectRetrievalFailureException | MATCH |  |
| 199 | `visits.add.unknownId` | `POST /api/visits` | 500 problem:ObjectOptimisticLockingFailureException | 500 problem:ObjectOptimisticLockingFailureException | MATCH |  |
| 200 | `specialties.add.existingId` | `POST /api/specialties` | 201 body | 201 body | MATCH |  |
| 201 | `specialties.add.unknownId` | `POST /api/specialties` | 500 problem:ObjectOptimisticLockingFailureException | 500 problem:ObjectOptimisticLockingFailureException | MATCH |  |
| 202 | `specialties.add.negativeId` | `POST /api/specialties` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 203 | `vets.add.existingId` | `POST /api/vets` | 201 body | 201 body | MATCH |  |
| 204 | `vets.get.afterMerge` | `GET /api/vets/3` | 200 body | 200 body | MATCH |  |
| 205 | `vets.add.unknownId` | `POST /api/vets` | 500 problem:ObjectOptimisticLockingFailureException | 500 problem:ObjectOptimisticLockingFailureException | MATCH |  |
| 206 | `vets.add.missingSpecialties` | `POST /api/vets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 207 | `vets.add.nullSpecialty` | `POST /api/vets` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 208 | `vets.update.specialtyNoName` | `PUT /api/vets/3` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 209 | `users.add.longUsername` | `POST /api/users` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 210 | `users.add.longRole` | `POST /api/users` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 211 | `users.add.emptyPassword` | `POST /api/users` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 212 | `users.add.stringEnabled` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 213 | `users.add.intEnabled` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 214 | `users.add.nullRole` | `POST /api/users` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 215 | `users.add.duplicateRoleInRequest` | `POST /api/users` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 216 | `nullDate.visit.dated` | `POST /api/owners/3/pets/3/visits` | 201 body | 201 body | MATCH |  |
| 217 | `nullDate.visit.undated` | `POST /api/owners/3/pets/3/visits` | 201 body | 201 body | MATCH |  |
| 218 | `nullDate.owners.get` | `GET /api/owners/3` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 219 | `nullDate.owners.update` | `PUT /api/owners/3` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 220 | `nullDate.owners.pet.get` | `GET /api/owners/3/pets/3` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 221 | `nullDate.owners.pet.update` | `PUT /api/owners/3/pets/3` | 204 | 204 | MATCH |  |
| 222 | `nullDate.pets.update` | `PUT /api/pets/3` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 223 | `nullDate.owners.list` | `GET /api/owners` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 224 | `nullDate.pets.list` | `GET /api/pets` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 225 | `nullDate.visits.list` | `GET /api/visits` | 200 [6] | 200 [6] | MATCH |  |

**225/225 cases identical** (status, content type, Location, WWW-Authenticate, CORS and security headers, normalised JSON body).
