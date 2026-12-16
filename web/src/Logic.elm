module Logic exposing
    ( Filters
    , Layout(..)
    , Slice
    , Theme(..)
    , emptySlice
    , filter
    , sliceEntries
    , themeFromFlag
    , themeToString
    , visibleSlice
    )

import Array exposing (Array)
import Data.Catalog exposing (Entry)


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
    }


type alias Slice =
    { start : Int
    , end : Int
    , top : Float
    , bottom : Float
    }


emptySlice : Slice
emptySlice =
    { start = 0
    , end = 0
    , top = 0
    , bottom = 0
    }


overscan : Layout -> Int
overscan layout =
    case layout of
        List ->
            35

        Grid ->
            8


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


filter : Filters -> Array Entry -> Array Entry
filter filters entries =
    let
        tokens =
            String.words (String.toLower (String.trim filters.query))
    in
    if
        String.isEmpty filters.provider
            && not filters.vision
            && not filters.audio
            && List.isEmpty tokens
    then
        entries

    else
        Array.filter (matches filters tokens) entries


matches : Filters -> List String -> Entry -> Bool
matches filters tokens entry =
    (String.isEmpty filters.provider || entry.providerId == filters.provider)
        && (not filters.vision || entry.model.capabilities.vision)
        && (not filters.audio || entry.model.capabilities.audio)
        && List.all (\token -> String.contains token entry.searchText) tokens


sliceEntries : Slice -> Array Entry -> List Entry
sliceEntries slice entries =
    Array.slice slice.start slice.end entries
        |> Array.toList


columnCount : Layout -> Float -> Int
columnCount layout width =
    case layout of
        List ->
            1

        Grid ->
            if width <= 768 then
                1

            else
                let
                    minCol =
                        rem 22

                    gap =
                        rem 0.85
                in
                max 1 (floor ((width + gap) / (minCol + gap)))


rowStride : Layout -> Float
rowStride layout =
    case layout of
        List ->
            rem 3.75

        Grid ->
            rem (20.25 + 0.85)


visibleSlice : Layout -> { width : Float, height : Float, scrollY : Float, catalogTop : Float } -> Int -> Slice
visibleSlice layout viewport count =
    let
        w =
            if viewport.width <= 0 then
                1280

            else
                viewport.width

        h =
            if viewport.height <= 0 then
                900

            else
                viewport.height

        cols =
            columnCount layout w

        stride =
            rowStride layout

        rows =
            if count == 0 then
                0

            else
                (count + cols - 1) // cols

        localY =
            max 0 (viewport.scrollY - viewport.catalogTop)

        buffer =
            overscan layout

        startRow =
            max 0 (floor (localY / stride) - buffer)

        endRow =
            min rows (floor ((localY + h) / stride) + 1 + buffer)
    in
    { start = startRow * cols
    , end = min count (endRow * cols)
    , top = toFloat startRow * stride
    , bottom = toFloat (max 0 (rows - endRow)) * stride
    }
