import { comparisonLabels } from '../../../src/views/utils/wiki/layout/equipmentComparison.ts'
Deno.test('Comparison tables preserve stat order and distinguish attack and guard', () => {
  const labels = comparisonLabels([
    'Name',
    'Phy',
    'Fire',
    'CritBoost',
    'Str',
    'Dex',
    'Phy',
    'Fir',
    'Skill',
    'Unique',
  ])
  if (
    labels.join('|') !==
      'Nome|Fís.|Fogo|Crít. / Reforço|FOR|DES|Guarda fís.|Guarda fogo|Habilidade|Unique'
  ) throw Error(labels.join('|'))
})
