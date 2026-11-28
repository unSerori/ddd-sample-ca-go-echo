// 配列を結合するかなどを指定することができるmergePatchの拡張版の関数
//
// target: object 連結される側json
// patch: object 連結する側json
// concatPaths: string[] | null=[] 配列を結合するかの制御
//     [] 空配列（`[]`）ならすべて上書き（std.mergePatchと同じ挙動）
//     具体的なパスの配列 パスを1つ以上渡すと対象の場合上書きではなく連結。現状、パスの先頭の固定と`.`を含むキー名には対応していない。
//     null 全ての配列が連結
// onNull: string='delete' patch側の値がnullだったときの挙動を管理する擬似的なEnum
//     "delete" キーごと消す（std.mergePatchと同じ挙動）
//     "keep" target側の値にする
//     "set" nullを値にする。
// failOnTypeMismatch: bool=false target側とpatch側の同一キーの値の型が不一致の場合に、エラーで終了する（手順を示すmsgあり）か、暗黙的に上書きするかどうか。
local mergePatchExt(target, patch, concatPaths=[], onNull='delete', failOnTypeMismatch=false) =
  // バリデーション
  assert std.isObject(target) : '`target` must be an object, got ' + std.type(target);
  assert std.isObject(patch) : '`patch` must be an object, got ' + std.type(patch);
  assert concatPaths == null || (std.isArray(concatPaths) && std.all([std.isString(concatPath) for concatPath in concatPaths])) : '`concatPaths` must be null or an array of string, got ' + std.type(concatPaths);
  assert std.member(['delete', 'keep', 'set'], onNull) : "`onNull` must be one of 'delete', 'keep', 'set', got " + std.type(onNull) + ', value: ' + std.toString(onNull);
  assert std.isBoolean(failOnTypeMismatch) : '`failOnTypeMismatch` must be a boolean, got ' + std.type(failOnTypeMismatch);

  // 関数定義

  // 対象のパスが指定されたパスの末尾に一致するかどうか
  local pathMatches(path, concatPath) = 
    local concatPathArr = std.split(concatPath, '.');
    local concatPathLength = std.length(concatPathArr);
    local pathLength = std.length(path);

    if concatPathLength > pathLength then false
    else std.slice(path, pathLength - concatPathLength, pathLength, 1) == concatPathArr;

  // 対象の配列が連結すべきかの判定を、キーを元に行う
  local shouldConcat(path) = concatPaths == null || std.any([pathMatches(path, concatPath) for concatPath in concatPaths]); // 空配列時は、対象の配列が空のため二つ目の条件がfalseを返す。

  // 再帰の葉が終わった後の処理
  local mergeLeaf(path, mergeTarget, mergePatch) = 
    if failOnTypeMismatch && mergeTarget != null && std.type(mergeTarget) != std.type(mergePatch) then error 'type mismatch at "' + std.join('.', path) + '", mergeTarget: ' + std.toString(mergeTarget) + ' type is ' + std.type(mergeTarget) + ', mergePatch: ' + std.toString(mergePatch)  + ' type is ' + std.type(mergePatch) + ', fix the patch json file structure to match the target, or remove failOnTypeMismatch( or set it to false) to overwrite with the patch value.'
    else if std.isArray(mergeTarget) && std.isArray(mergePatch) && shouldConcat(path) then mergeTarget + mergePatch
    else mergePatch;

  // 再帰関数定義
  local merge(path, mergeTarget, mergePatch) = 
    if std.isObject(mergeTarget) && std.isObject(mergePatch) then // 両方オブジェクトな時は、まだ葉ではない可能性があるため、再帰呼び出しの可能性がある
      // 両方のオブジェクトのキーのみを和集合する。
      local bothObjectsUnionKeys = std.setUnion(std.objectFields(mergeTarget), std.objectFields(mergePatch));

      // 対象のキーを除外するかどうか。
      local shouldExclude(key) = 
        if !std.objectHas(mergePatch, key) || mergePatch[key] != null then false // 前提として、アクセスできない場合又は対象のキーの値がnullでないならこの話に関係ない
        else if onNull == 'delete' then true // 指示通り問答無用
        else if onNull == 'keep' then !std.objectHas(mergeTarget, key) // 保持すべき対象の値（mergeTarget[key]）があるなら除外してはいけない
        else if onNull == 'set' then false // mergePatch[key]がnullでも関係なく他と同じ挙動
        else error 'unreachable onNull: ' + std.toString(onNull);

      // （それぞれのキーについて、）付き合わせる相手がなければ終了、あれば掘る（mergeを相互再帰）。
      local mergeOrPick(key) = // NOTE: 今回隠しフィールドがないため`key in mergePatch`でも動作する
        if !std.objectHas(mergePatch, key) then mergeTarget[key]
        else if !std.objectHas(mergeTarget, key) then mergePatch[key]
        else if mergePatch[key] == null then (
          if onNull == 'keep' then mergeTarget[key]
          else if onNull == 'set' then null
          else error 'unreachable onNull: ' + std.toString(onNull)
        )
        else if mergePatch[key] != null then merge(path + [key], mergeTarget[key], mergePatch[key]) // ここまでで、両方キーがあることは確定
        else error 'unreachable, path: ' + std.join('.', path) + ', key: ' + key; 

      { [key]: mergeOrPick(key) for key in bothObjectsUnionKeys if !shouldExclude(key) }

    else mergeLeaf(path, mergeTarget, mergePatch);

  merge([], target, patch);

mergePatchExt

// 以下の使用は想定はされるものの、現状は不要と判断

// キー名に`.`を含む: エスケープが必要
// パスについて、冒頭から末尾までの一致: 仕組みが必要