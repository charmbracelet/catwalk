module Logic exposing
    ( Direction(..)
    , Filters
    , FindOptions
    , Layout(..)
    , Slice
    , Sort(..)
    , SortColumn(..)
    , Theme(..)
    , columnCount
    , filter
    , findMatches
    , findRegex
    , nextSort
    , rowStride
    , scrollTarget
    , sortEntries
    , themeFromFlag
    , themeToString
    , visibleSlice
    )

import Data.Catalog exposing (Entry)
import Data.Model as Model
import Format
import Regex exposing (Regex)


{-| Which table column a sort is driven by. Each maps to a header that
can be clicked.
-}
type SortColumn
    = Name
    | Context
    | Input
    | Output
    | CacheHit


{-| Sort order. `Asc` is small-to-large / A-to-Z; `Desc` the reverse.
-}
type Direction
    = Asc
    | Desc


{-| The table's sort state. `Unsorted` is the crafted catalog order
(provider registry, then each config's own model order); clicking a
header leaves it, clicking the active header a third time returns.
-}
type Sort
    = Unsorted
    | Sorted SortColumn Direction


{-| The order a column starts in when first clicked. Numeric columns
lead with the biggest values (the useful view); names lead A-to-Z.
-}
defaultDirection : SortColumn -> Direction
defaultDirection column =
    case column of
        Name ->
            Asc

        Context ->
            Desc

        Input ->
            Desc

        Output ->
            Desc

        CacheHit ->
            Desc


flipDirection : Direction -> Direction
flipDirection direction =
    case direction of
        Asc ->
            Desc

        Desc ->
            Asc


{-| Advance the sort for a clicked column. The cycle visits both
directions before clearing: first click sets the column's default
direction, a second flips to the other, a third returns to the crafted
order. Clicking a different column starts that one fresh. Keying the
step off `defaultDirection` (rather than a fixed Asc/Desc order) is
what keeps the non-default direction reachable for columns that start
Descending.
-}
nextSort : SortColumn -> Sort -> Sort
nextSort column current =
    case current of
        Unsorted ->
            Sorted column (defaultDirection column)

        Sorted active dir ->
            if active /= column then
                Sorted column (defaultDirection column)

            else if dir == defaultDirection column then
                Sorted column (flipDirection dir)

            else
                Unsorted


invertOrder : Order -> Order
invertOrder order =
    case order of
        LT ->
            GT

        GT ->
            LT

        EQ ->
            EQ


cacheValue : Entry -> Float
cacheValue entry =
    Maybe.withDefault -1 entry.model.pricing.cacheHit


compareColumn : SortColumn -> Entry -> Entry -> Order
compareColumn column a b =
    case column of
        Name ->
            compare (String.toLower a.model.name) (String.toLower b.model.name)

        Context ->
            compare a.model.contextWindow b.model.contextWindow

        Input ->
            compare a.model.pricing.input b.model.pricing.input

        Output ->
            compare a.model.pricing.output b.model.pricing.output

        CacheHit ->
            compare (cacheValue a) (cacheValue b)


sortEntries : Sort -> List Entry -> List Entry
sortEntries sort entries =
    case sort of
        Unsorted ->
            entries

        Sorted column Asc ->
            List.sortWith (compareColumn column) entries

        Sorted column Desc ->
            List.sortWith (\a b -> invertOrder (compareColumn column a b)) entries


type Layout
    = Grid
    | List


type Theme
    = System
    | Light
    | Dark


type alias Filters =
    { query : String
    , provider : String
    , vision : Bool
    , audio : Bool
    , reasoning : Bool
    }


type alias Slice =
    { start : Int
    , end : Int
    , top : Float
    , bottom : Float
    }


overscan : Int
overscan =
    32


rem : Float -> Float
rem n =
    n * 16


themeFromFlag : String -> Theme
themeFromFlag value =
    case value of
        "light" ->
            Light

        "dark" ->
            Dark

        _ ->
            System


themeToString : Theme -> String
themeToString theme =
    case theme of
        System ->
            "system"

        Light ->
            "light"

        Dark ->
            "dark"


filter : Filters -> List Entry -> List Entry
filter filters entries =
    List.filter (matches filters) entries


matches : Filters -> Entry -> Bool
matches filters entry =
    matchesQuery filters.query entry
        && matchesProvider filters.provider entry
        && (not filters.vision || entry.model.capabilities.vision)
        && (not filters.audio || entry.model.capabilities.audio)
        && (not filters.reasoning || Model.canReason entry.model)


matchesQuery : String -> Entry -> Bool
matchesQuery query entry =
    let
        tokens =
            String.words (String.toLower (String.trim query))
    in
    if List.isEmpty tokens then
        True

    else
        let
            hay =
                String.toLower (haystack entry)
        in
        List.all (\token -> String.contains token hay) tokens


matchesProvider : String -> Entry -> Bool
matchesProvider providerId entry =
    String.isEmpty providerId || entry.provider.id == providerId


type alias FindOptions =
    { caseSensitive : Bool
    , wholeWord : Bool
    }


findRegex : FindOptions -> String -> Maybe Regex
findRegex options query =
    let
        needle =
            String.trim query
    in
    if String.isEmpty needle then
        Nothing

    else
        let
            escaped =
                escapeRegex needle

            body =
                if options.wholeWord then
                    "\\b" ++ escaped ++ "\\b"

                else
                    escaped
        in
        Regex.fromStringWith
            { caseInsensitive = not options.caseSensitive
            , multiline = False
            }
            body


escapeRegex : String -> String
escapeRegex source =
    String.foldl
        (\char acc ->
            if String.contains (String.fromChar char) "\\^$.|?*+()[]{}" then
                acc ++ "\\" ++ String.fromChar char

            else
                acc ++ String.fromChar char
        )
        ""
        source


findMatches : FindOptions -> String -> List Entry -> List Int
findMatches options query entries =
    case findRegex options query of
        Nothing ->
            []

        Just regex ->
            entries
                |> List.indexedMap Tuple.pair
                |> List.filter (\( _, entry ) -> Regex.contains regex (haystack entry))
                |> List.map Tuple.first


haystack : Entry -> String
haystack entry =
    let
        model =
            entry.model

        effort =
            model.reasoning.effortLevels
                |> List.concatMap (\level -> [ level.value, level.display ])
                |> String.join " "

        vision =
            if model.capabilities.vision then
                "vision"

            else
                ""

        audio =
            if model.capabilities.audio then
                "audio"

            else
                ""

        cacheCreate =
            model.pricing.cacheCreate
                |> Maybe.map Format.price
                |> Maybe.withDefault ""

        cacheHit =
            model.pricing.cacheHit
                |> Maybe.map Format.price
                |> Maybe.withDefault ""
    in
    [ entry.model.name
    , entry.model.id
    , entry.provider.name
    , entry.provider.id
    , Format.price model.pricing.input
    , Format.price model.pricing.output
    , cacheCreate
    , cacheHit
    , Format.tokens model.contextWindow
    , Format.thinking model.reasoning.thinking
    , effort
    , Maybe.withDefault "" model.reasoning.defaultEffortLevel
    , vision
    , audio
    ]
        |> String.join " "


columnCount : Layout -> Float -> Int
columnCount layout width =
    case layout of
        List ->
            1

        Grid ->
            let
                minCol =
                    rem 20

                gap =
                    rem 0.85
            in
            max 1 (floor ((width + gap) / (minCol + gap)))


rowStride : Layout -> Float -> Float
rowStride layout width =
    case layout of
        List ->
            rem 3.2

        Grid ->
            {- Card height (20.25rem) plus the grid gap (0.85rem). Cards
               are uniform so the virtual row stride stays exact, but tall
               enough that the longest content (four cost rows + a wrapped
               effort ladder) fits without clipping.
            -}
            rem (20.25 + 0.85)


visibleSlice : Layout -> { width : Float, height : Float } -> Float -> Int -> Slice
visibleSlice layout viewport scrollTop count =
    let
        cols =
            columnCount layout viewport.width

        stride =
            rowStride layout viewport.width

        rows =
            if count == 0 then
                0

            else
                (count + cols - 1) // cols

        height =
            if viewport.height <= 0 then
                800

            else
                viewport.height

        startRow =
            max 0 (floor (scrollTop / stride) - overscan)

        endRow =
            min rows (floor ((scrollTop + height) / stride) + 1 + overscan)
    in
    { start = startRow * cols
    , end = min count (endRow * cols)
    , top = toFloat startRow * stride
    , bottom = toFloat (max 0 (rows - endRow)) * stride
    }


scrollTarget : Layout -> { width : Float, height : Float } -> Float -> Int -> Float
scrollTarget layout viewport scrollTop itemIndex =
    let
        cols =
            max 1 (columnCount layout viewport.width)

        stride =
            rowStride layout viewport.width

        y =
            toFloat (itemIndex // cols) * stride

        height =
            if viewport.height <= 0 then
                800

            else
                viewport.height
    in
    if y < scrollTop then
        y

    else if y + stride > scrollTop + height then
        max 0 (y + stride - height)

    else
        scrollTop
